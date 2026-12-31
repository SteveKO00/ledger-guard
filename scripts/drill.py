"""Synthetic pg.sh fixture only. Keep the original database available for comparison."""
import hashlib
import http.client
import json
import os
from pathlib import Path
import subprocess
from contextlib import contextmanager
from time import monotonic, sleep
from uuid import uuid4


def run(*args):
    return subprocess.check_output(args, text=True, timeout=40).strip()


def sql(db, query):
    return run("psql", "-XAt", "-v", "ON_ERROR_STOP=1", "-d", db, "-c", query)


def state(db):
    return [sql(db, q) for q in (
        "SELECT id,balance,frozen FROM accounts ORDER BY id",
        "SELECT account_id,sum(delta) FROM entries GROUP BY account_id ORDER BY account_id",
        "SELECT * FROM entries ORDER BY id",
        "SELECT * FROM transfers ORDER BY id",
        "SELECT * FROM idempotency ORDER BY client_id,operation,key_digest",
        "SELECT * FROM audit_events ORDER BY event_id",
        "SELECT * FROM outbox ORDER BY target,event_id",
        "SELECT * FROM clients ORDER BY id",
        "SELECT * FROM identities ORDER BY client_id",
        "SELECT * FROM sessions ORDER BY token_digest",
        "SELECT * FROM wallet_requests ORDER BY id",
        "SELECT * FROM wallet_reviews ORDER BY request_id",
        "SELECT * FROM clearing_requests ORDER BY id",
        "SELECT * FROM clearing_reviews ORDER BY request_id",
        "SELECT * FROM clearing_reversals ORDER BY original",
        "SELECT * FROM clearing_budget ORDER BY actor",
        "SELECT * FROM risk_alerts ORDER BY id",
        "SELECT * FROM risk_reviews ORDER BY alert_id",
        "SELECT * FROM risk_freeze_links ORDER BY alert_id",
        "SELECT * FROM risk_cursor ORDER BY singleton",
        "SELECT * FROM investigation_requests ORDER BY id",
        "SELECT * FROM investigation_reviews ORDER BY request_id",
        "SELECT * FROM day_checks ORDER BY id",
        "SELECT * FROM reconciliation_runs ORDER BY id",
        "SELECT * FROM reconciliation_schedule ORDER BY singleton")]


@contextmanager
def api():
    env = {k: v for k, v in os.environ.items() if not k.startswith("LG_") and k != "PGPASSWORD"}
    env["LG_SOCKET"] = str(root)
    with subprocess.Popen([root / "api", "--lab-defaults"], env=env) as p:
        try:
            for _ in range(100):
                if p.poll() is not None:
                    raise RuntimeError("API exited")
                try:
                    conn = http.client.HTTPConnection("127.0.0.1", 9091, timeout=1)
                    conn.request("GET", "/ready")
                    if conn.getresponse().status == 200:
                        break
                except OSError:
                    pass
                finally:
                    conn.close()
                sleep(0.05)
            else:
                raise RuntimeError("API unavailable")
            yield
        finally:
            p.terminate()
            p.wait(timeout=5)


def post(key, amount, status, replay=False):
    conn = http.client.HTTPConnection("127.0.0.1", 8080, timeout=5)
    try:
        conn.request("POST", "/v1/transfers", json.dumps(dict(
            source_account_id=fixture["A"], destination_account_id=fixture["B"],
            amount_vnd=amount, currency="VND")), {"Content-Type": "application/json",
            "X-API-Key": fixture["LG_KEY"], "Idempotency-Key": key})
        response = conn.getresponse()
        assert response.status == status, response.status
        assert (response.getheader("Idempotent-Replay") == "true") == replay
        return json.load(response)
    finally:
        conn.close()


def auth(method, path, status, payload=None, token=None, key=None):
    conn = http.client.HTTPConnection("127.0.0.1", 8080, timeout=5)
    try:
        headers = {"Content-Type": "application/json"}
        if token is not None:
            headers["Authorization"] = "Bearer " + token
        if key is not None:
            headers["X-API-Key"] = key
        conn.request(method, path, json.dumps(payload) if payload is not None else "", headers)
        response = conn.getresponse()
        assert response.status == status, response.status
        return json.load(response)
    finally:
        conn.close()


root = Path(os.environ["LG_SOCKET"])
assert os.environ["PGDATABASE"] == "ledger" and (root / "data/postmaster.pid").exists()
path = root / "private.dump"
run("go", "run", "./cmd/lg", "seed")
run("go", "build", "-o", str(root / "api"), "./cmd/api")
fixture = dict(line.split("=", 1) for line in (root / "client.env").read_text().splitlines())
key, denied = str(uuid4()), str(uuid4())
with api():
    first = post(key, 200000, 201)
    rejection = post(denied, 600000, 403)
    credentials = dict(username="restore_" + uuid4().hex[:12],
                       password="synthetic restore passphrase")
    registered = auth("POST", "/v1/auth/register", 201, credentials)
    old_token = auth("POST", "/v1/auth/login", 200, credentials)["session_token"]
    auth("GET", "/v1/transfers", 200, token=old_token)
    admin_key = uuid4().hex + uuid4().hex
    admin_digest = hashlib.sha256(admin_key.encode()).hexdigest()
    sql("ledger", "INSERT INTO clients VALUES('" + str(uuid4()) + "','" +
        admin_digest + "','admin',true)")
    original, compensation = str(uuid4()), str(uuid4())
    base = "/v1/clearing/" + registered["account_id"] + "/"
    deposit = dict(direction="deposit", amount_vnd="100")
    inverse = dict(direction="withdrawal", amount_vnd="100")
    auth("POST", base + original + "/request", 202, deposit, token=old_token)
    auth("POST", base + original + "/approve", 200, deposit, key=admin_key)
    reverse = base + compensation + "/reverse/" + original + "/"
    auth("POST", reverse + "request", 202, inverse, token=old_token)
    auth("POST", reverse + "approve", 200, inverse, key=admin_key)
    # Force a high-value clearing observation without changing net balances.
    risk_original, risk_reverse = str(uuid4()), str(uuid4())
    high = dict(direction="deposit", amount_vnd="400000")
    low = dict(direction="withdrawal", amount_vnd="400000")
    auth("POST", base + risk_original + "/request", 202, high, token=old_token)
    auth("POST", base + risk_original + "/approve", 200, high, key=admin_key)
    rp = base + risk_reverse + "/reverse/" + risk_original + "/"
    auth("POST", rp + "request", 202, low, token=old_token)
    auth("POST", rp + "approve", 200, low, key=admin_key)
    assert sql("ledger", "SELECT risk_observe('clearing','" + risk_original + "')") == "t"
    alert = sql("ledger", "SELECT id FROM risk_alerts WHERE source_id='" + risk_original + "'")
    review = "/v1/admin/risk/" + alert + "/review/false_positive"
    auth("POST", review, 200, key=admin_key)
    assert sql("ledger", "SELECT reconcile_tick()") == "PASS"
    schedule_before = sql("ledger", "SELECT next_day FROM reconciliation_schedule")
    # Persist a failed revisit and its backoff across backup/restore.
    sql("ledger", "REVOKE INSERT ON day_checks FROM lg_reconciler")
    assert sql("ledger", "SELECT reconcile_tick()") == "RETRY"
    sql("ledger", "GRANT INSERT ON day_checks TO lg_reconciler")
    retry_before = sql("ledger", "SELECT retry_after,failures,revisit_offset FROM reconciliation_schedule")
    before = state("ledger")
    cutoff = monotonic()
    run("pg_dump", "-Fc", "-f", str(path), "ledger")
    auth("POST", "/v1/auth/logout", 200, token=old_token)
    sql("ledger", "UPDATE accounts SET frozen=true WHERE balance=800000")
    incident = monotonic()

run("createdb", "restore_check")
run("pg_restore", "--exit-on-error", "-d", "restore_check", str(path))
assert state("restore_check") == before
assert sql("restore_check", "SELECT count(*) FROM drift") == "0"
assert sql("ledger", "SELECT count(*) FROM accounts WHERE frozen") == "1"
# The restored snapshot contains a session revoked after the backup.
# Revoke every restored live token before exposing the API, using the
# existing audited routine. Never print credentials or token digests.
assert sql("restore_check", "SELECT count(*) FROM sessions WHERE revoked_at IS NULL") == "1"
assert sql("restore_check", "SELECT bool_and(identity_logout(token_digest,gen_random_uuid())) FROM sessions WHERE revoked_at IS NULL") == "t"
assert sql("restore_check", "SELECT count(*) FROM sessions WHERE revoked_at IS NULL") == "0"
verified = monotonic()
sql("postgres", "ALTER DATABASE ledger RENAME TO incident_source")
sql("postgres", "ALTER DATABASE restore_check RENAME TO ledger")
with api():
    ready = monotonic()
    assert post(key, 200000, 201, True) == first
    assert post(denied, 600000, 403, True) == rejection
    assert state("ledger")[:5] == before[:5]
    auth("GET", "/v1/transfers", 401, token=old_token)
    fresh_token = auth("POST", "/v1/auth/login", 200, credentials)["session_token"]
    auth("GET", "/v1/transfers", 200, token=fresh_token)
    assert sql("ledger", "SELECT count(*) FROM accounts WHERE id=\x27" + registered["account_id"] + "\x27 AND balance=0") == "1"
    assert auth("POST", reverse + "approve", 200, inverse, key=admin_key)["code"] == "POSTED"
    assert sql("ledger", "SELECT count(*) FROM clearing_reversals") == "2"
    assert sql("ledger", "SELECT count(*) FROM entries WHERE batch IN (SELECT id FROM clearing_requests)") == "8"
    assert state("ledger")[:5] == before[:5]
    assert auth("POST", review, 200, key=admin_key)["code"] == "REVIEWED"
    assert sql("ledger", "SELECT count(*) FROM risk_reviews WHERE alert_id='" + alert + "'") == "1"
    assert sql("ledger", "SELECT risk_observe('clearing','" + risk_original + "')") == "f"
    assert sql("ledger", "SELECT next_day FROM reconciliation_schedule") == schedule_before
    assert sql("ledger", "SELECT count(*) FROM reconciliation_runs") == "2"
    assert sql("ledger", "SELECT retry_after,failures,revisit_offset FROM reconciliation_schedule") == retry_before
    # Simulate elapsed retry delay in this isolated fixture, then resume.
    sql("ledger", "UPDATE reconciliation_schedule SET retry_after=\x27-infinity\x27")
    assert sql("ledger", "SELECT reconcile_tick()") == "PASS"
    assert sql("ledger", "SELECT count(*) FROM reconciliation_runs") == "3"
    assert sql("ledger", "SELECT count(*) FROM reconciliation_runs WHERE outcome=\x27RETRY\x27") == "1"
    assert auth("GET", "/v1/admin/reconciliation", 200, key=admin_key)["items"][0]["outcome"] == "PASS"
    ops = auth("GET", "/v1/admin/operations/overview", 200, key=admin_key)
    assert ops["role"] == "admin" and ops["items"][0]["drift"] == 0
    assert ops["items"][0]["wallets"] == 3
    auth("GET", "/v1/admin/operations/overview", 403, token=fresh_token)
    customer = auth("GET", "/v1/wallets", 200, token=fresh_token)
    assert len(customer["wallets"]) == 1
    assert customer["wallets"][0]["id"] == registered["account_id"]
    assert customer["wallets"][0]["balance_vnd"] == "0"
    auth("GET", "/v1/wallets", 401, token=old_token)
    assert post(str(uuid4()), 1, 201)["transfer_id"] != first["transfer_id"]
    recovered = monotonic()
    assert sql("ledger", "SELECT count(*) FROM drift") == "0"
    assert sql("ledger", "SELECT count(*) FROM transfers") == "2"
    assert sql("ledger", "SELECT string_agg(balance::text, ',' ORDER BY balance) FROM accounts") == "0,300001,799999"
print(f"SQL={verified-incident:.3f}s ready={ready-incident:.3f}s fresh_write={recovered-incident:.3f}s "
      f"snapshot_age_at_fault={incident-cutoff:.3f}s lost=1_freeze restored_sessions_revoked=1 clearing_reversal_replay=1 risk_review_replay=1 reconciliation_restore=1 reconciliation_retry_resume=1 operations_restore=1 customer_restore=1 bytes={path.stat().st_size} drift=0")
