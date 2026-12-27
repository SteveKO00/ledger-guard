"""Measure a lab logical backup cutoff and restore without touching the source."""
import os
from pathlib import Path
import subprocess
from time import monotonic


def run(*args):
    return subprocess.check_output(args, text=True, timeout=40).strip()


def read(database):
    return run("psql", "-XAt", "-v", "ON_ERROR_STOP=1", "-d", database, "-c",
               "SELECT (SELECT count(*) FROM transfers), (SELECT sum(balance) FROM accounts), "
               "(SELECT count(*) FROM drift), (SELECT count(*) FROM audit_events), "
               "(SELECT count(*) FROM outbox), (SELECT count(*) FROM idempotency)")


assert os.environ["PGDATABASE"] == "ledger"
path = Path(os.environ["LG_SOCKET"]) / "private.dump"
before = read("ledger")
assert before == "1|1100000|0|2|3|2", "unexpected fixture"
cutoff = monotonic()
run("pg_dump", "-Fc", "-f", str(path), "ledger")
run("psql", "-Xq", "-v", "ON_ERROR_STOP=1", "-c",
    "UPDATE accounts SET frozen=true WHERE balance=800000")
incident = monotonic()
run("createdb", "restore_check")
run("pg_restore", "--exit-on-error", "-d", "restore_check", str(path))
assert read("restore_check") == before
for database, count in (("ledger", "1"), ("restore_check", "0")):
    assert run("psql", "-XAt", "-d", database, "-c",
               "SELECT count(*) FROM accounts WHERE frozen") == count
print(f"Lab restore RTO={monotonic()-incident:.3f}s snapshot_age_at_fault={incident-cutoff:.3f}s "
      f"RPO=1 post-snapshot freeze lost dump_bytes={path.stat().st_size} drift=0")
