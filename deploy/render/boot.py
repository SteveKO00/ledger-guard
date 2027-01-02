"""Render-only initialization. All database secrets stay out of argv and logs."""
import hashlib
import hmac
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
from urllib.parse import parse_qs, unquote, urlsplit


def parse_url(raw):
    u = urlsplit(raw)
    args = parse_qs(u.query, strict_parsing=True, keep_blank_values=True)
    if (u.scheme not in ("postgres", "postgresql") or u.port not in (5432, None)
            or not re.fullmatch(r"ep-[a-z0-9-]+(?:[.][a-z0-9-]+)+[.]neon[.]tech", u.hostname or "")
            or u.hostname.split(".")[0].endswith("-pooler")
            or not re.fullmatch(r"/[a-zA-Z0-9_]+", u.path)
            or not re.fullmatch(r"[a-zA-Z0-9_]+", u.username or "")
            or not u.password or u.fragment or set(args) - {"sslmode", "channel_binding", "sslrootcert"}
            or args.get("sslmode", ["verify-full"]) not in (["require"], ["verify-full"])
            or args.get("channel_binding", ["require"]) != ["require"]
            or args.get("sslrootcert", ["system"]) != ["system"]):
        raise ValueError("expected a direct Neon URL")
    return dict(PGHOST=u.hostname, PGPORT="5432", PGUSER=u.username,
                PGDATABASE=u.path[1:], PGPASSWORD=unquote(u.password),
                PGSSLMODE="verify-full", PGSSLROOTCERT="system", PGCHANNELBINDING="require")


def provision(directory, pg):
    # Dedicated database only. Never use a pooled endpoint for DDL. Keep
    # membership and CREATE grants for definer roles inside this transaction.
    def key(label):
        return hmac.new(pg["PGPASSWORD"].encode(),
                        ("ledger-guard-render-v1/" + label).encode(), "sha256").hexdigest()

    checker = key("checker")
    digest = hashlib.sha256(checker.encode()).hexdigest()
    password = key("api")
    parts = []
    roles = []
    for n in range(1, 12):
        sql = Path(f"migrations/{n:03}.sql").read_text().strip()
        if not sql.startswith("BEGIN;") or not sql.endswith("COMMIT;"):
            raise ValueError("migration transaction shape")
        parts.append(sql[6:-7])
        roles.extend(re.findall(r"^CREATE ROLE (lg_[a-z]+) NOLOGIN;", sql, re.M))
    version = hashlib.sha256("\n".join(parts).encode()).hexdigest()
    def role_grants(m):
        role = m.group(1)
        return (m.group(0) + f"\nGRANT {role} TO CURRENT_USER WITH INHERIT TRUE, SET TRUE;"
                + f"\nGRANT CREATE ON SCHEMA public TO {role};")
    migrations = re.sub(r"^CREATE ROLE (lg_[a-z]+) NOLOGIN;", role_grants, "\n".join(parts), flags=re.M)
    # Neon rejects precomputed SCRAM verifiers. Supply the generated value as
    # COPY data via stdin, never in argv, a script or a client SQL statement.
    script = r"""
BEGIN;
SET LOCAL search_path=pg_catalog,public;
SET LOCAL lock_timeout='10s';
SET LOCAL statement_timeout='30s';
SELECT pg_advisory_xact_lock(81243802);
SELECT to_regclass('public.lg_demo_config') IS NULL AS fresh \gset
\if :fresh
DO $$ BEGIN
 IF EXISTS(SELECT FROM pg_class WHERE relnamespace='public'::regnamespace)
 OR EXISTS(SELECT FROM pg_proc WHERE pronamespace='public'::regnamespace)
 OR EXISTS(SELECT FROM pg_roles WHERE rolname ~ '^lg_')
 THEN RAISE EXCEPTION 'dedicated empty database required'; END IF;
END $$;
SET LOCAL search_path=public;
SET LOCAL password_encryption='scram-sha-256';
CREATE ROLE lg_api NOLOGIN;
CREATE ROLE lg_worker NOLOGIN;
""" + migrations + f"""
REVOKE CREATE ON SCHEMA public FROM {','.join(roles)};
CREATE TABLE public.lg_demo_config (
 activation_pending boolean NOT NULL DEFAULT true,
 singleton boolean PRIMARY KEY CHECK(singleton), version text NOT NULL,
 recipient uuid NOT NULL REFERENCES accounts, reviewer uuid NOT NULL REFERENCES clients
);
REVOKE ALL ON lg_demo_config FROM PUBLIC, lg_api, lg_worker;
DO $$ DECLARE sink uuid:=gen_random_uuid(); dest uuid:=gen_random_uuid(); reviewer uuid:=gen_random_uuid();
BEGIN
 INSERT INTO clients(id,key_digest,role) VALUES
   (sink,encode(sha256(convert_to(gen_random_uuid()::text,'UTF8')),'hex'),'operator'),
   (reviewer,'{digest}','admin');
 INSERT INTO accounts(id,owner_id,balance) VALUES(dest,sink,0);
 INSERT INTO lg_demo_config(singleton,version,recipient,reviewer) VALUES(true,'{version}',dest,reviewer);
END $$;
""" + r"""
\endif
SET LOCAL search_path=pg_catalog,public;
""" + f"""
DO $$ BEGIN
 IF (SELECT array_agg(version ORDER BY version) FROM schema_versions)
    IS DISTINCT FROM ARRAY(SELECT generate_series(1,11))
 OR NOT EXISTS(SELECT FROM lg_demo_config d JOIN clients c ON c.id=d.reviewer
   JOIN accounts a ON a.id=d.recipient WHERE d.version='{version}' AND c.key_digest='{digest}'
   AND c.role='admin' AND c.active)
 OR EXISTS(SELECT FROM drift)
 OR EXISTS(SELECT FROM pg_roles WHERE rolname='lg_api' AND (rolsuper OR rolcreaterole OR rolcreatedb OR rolbypassrls))
 OR EXISTS(SELECT FROM pg_auth_members WHERE member='lg_api'::regrole)
 OR has_schema_privilege('lg_api','public','CREATE')
 OR has_table_privilege('lg_api','public.entries','INSERT')
 OR has_table_privilege('lg_api','public.lg_demo_config','SELECT')
 THEN RAISE EXCEPTION 'incompatible database'; END IF;
END $$;
SELECT 'recipient=' || recipient FROM lg_demo_config;
COMMIT;
""" + r"""
-- Keep role creation and password changes in different provider commits.
-- A failed activation leaves a sealed NOLOGIN role. Serialize retries and
-- never re-enable a deliberately disabled, previously active account.
BEGIN;
SET LOCAL search_path=pg_catalog,public;
SET LOCAL lock_timeout='10s';
SET LOCAL password_encryption='scram-sha-256';
SELECT pg_advisory_xact_lock(81243802);
SELECT COALESCE((to_jsonb(c)->>'activation_pending')::boolean,false) AS activate
 FROM public.lg_demo_config c FOR UPDATE \gset
\if :activate
DO $$ BEGIN
 IF (SELECT rolcanlogin FROM pg_roles WHERE rolname='lg_api')
 THEN RAISE EXCEPTION 'unexpected login'; END IF;
END $$;
CREATE TEMP TABLE lg_activation (val text NOT NULL) ON COMMIT DROP;
\copy pg_temp.lg_activation(val) FROM pstdin
DO $activate$
DECLARE secret text;
BEGIN
 SELECT val INTO STRICT secret FROM pg_temp.lg_activation;
 IF secret !~ '^[0-9a-f]{64}$' THEN RAISE EXCEPTION 'invalid activation'; END IF;
 EXECUTE format('ALTER ROLE lg_api LOGIN PASSWORD %L',secret);
EXCEPTION WHEN OTHERS THEN
 RAISE EXCEPTION 'API activation failed' USING ERRCODE=SQLSTATE;
END $activate$;
UPDATE public.lg_demo_config SET activation_pending=false;
\else
DO $$ BEGIN
 IF NOT (SELECT rolcanlogin FROM pg_roles WHERE rolname='lg_api')
 THEN RAISE EXCEPTION 'disabled account'; END IF;
END $$;
\endif
COMMIT;
"""
    path = directory / "init.sql"
    path.write_text(script)
    try:
        result = subprocess.run(["psql", "-XqAtw", "-v", "ON_ERROR_STOP=1", "-v", "VERBOSITY=verbose", "-f", str(path)],
                                env={**{k: v for k, v in os.environ.items() if not k.startswith("PG")},
                                     **pg, "PGCONNECT_TIMEOUT": "12"},
                                input=password + "\n\\.\n", capture_output=True, text=True, timeout=90)
    finally:
        path.unlink(missing_ok=True)
    if result.returncode:
        # Never surface SQL text, addresses or credential material.
        match = re.search(r"init.sql:(\d+):", result.stderr)
        state = re.search(r"(?:ERROR|FATAL): +([0-9A-Z]{5}):", result.stderr)
        raise RuntimeError("bootstrap refused at step " + (match[1] if match else "connect")
                           + " SQLSTATE " + (state[1] if state else "unknown"))
    recipient = re.findall(r"^recipient=([0-9a-f-]{36})$", result.stdout, re.M)
    if len(recipient) != 1:
        raise ValueError("missing fixture")
    (directory / "lg_api").mkdir(mode=0o700)
    (directory / "lg_api/password").write_text(password)
    (directory / "client.env").write_text("B=" + recipient[0] + "\n")
    (directory / "admin.key").write_text(checker)
    (directory / "tour.key").write_text(key("tour"))


def main():
    os.umask(0o077)
    raw = os.environ.pop("LG_NEON_URL", None)
    if raw is None:
        if os.environ.get("LG_STORAGE", "temporary") != "temporary":
            sys.exit("Persistent database configuration required")
        os.execvp("bash", ["bash", "scripts/pg.sh", "bash", "run.sh"])
    pg = parse_url(raw)
    directory = Path(tempfile.mkdtemp(prefix="lg."))
    provision(directory, pg)
    env = {k: v for k, v in os.environ.items() if not k.startswith("PG")}
    env.update(LG_SOCKET=str(directory), LG_STORAGE="neon",
               LG_DB_HOST=pg["PGHOST"], LG_DB_NAME=pg["PGDATABASE"])
    os.execvpe("bash", ["bash", "run.sh"], env)


if __name__ == "__main__":
    try:
        main()
    except RuntimeError as e:
        sys.exit(str(e))
    except Exception:
        sys.exit("Database initialization failed. Check the direct URL, provider and schema.")
