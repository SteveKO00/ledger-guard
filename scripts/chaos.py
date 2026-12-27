"""Only run fault cases inside the newly provisioned lab cluster."""
import os
import subprocess
import sys

cases = {
    "duplicate": "Replay20", "race": "BalanceRace", "timeout": "TimeoutBeforeCommit",
    "lost-response": "LostReply", "schema": "SchemaAndCanary", "policy": "Policy",
    "limit": "Demo", "429": "RateLimit", "auth": "AuthAndReversal", "db": "DBDown",
    "audit": "AuditRollback", "strict": "Strict"
}
case = os.getenv("CASE") or "all"
if case != "all" and case not in cases:
    sys.exit("Unknown case. Choose " + ", ".join(cases))
pattern = "|".join(cases.values()) if case == "all" else cases[case]
subprocess.run(["go", "test", "-count=1", "-v", "-timeout=90s", "./tests",
                "-run", "^Test(" + pattern + ")$"], check=True, timeout=120)
