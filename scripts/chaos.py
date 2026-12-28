"""Only run fault cases inside the newly provisioned lab cluster."""
import os
import subprocess
import sys

cases = {
    "duplicate": "Replay20", "race": "BalanceRace", "timeout": "TimeoutBeforeCommit",
    "lost-response": "LostReply", "schema": "SchemaAndCanary", "policy": "Policy",
    "limit": "Demo", "429": "RateLimit", "auth": "AuthAndReversal", "db": "DBDown",
    "audit": "AuditRollback", "strict": "Strict", "controls": "WalletControls", "authority": "WalletAuthority"
}
case = os.getenv("CASE") or "all"
if case in {"aws", "dlq", "worker", "s3", "sqs"}:
    subprocess.run(["make", "aws-test"], check=True, timeout=180)
    sys.exit(0)
if case != "all" and case not in cases:
    sys.exit("Unknown case. Choose " + ", ".join(cases))
pattern = "|".join(cases.values()) if case == "all" else cases[case]
subprocess.run(["go", "test", "-count=1", "-v", "-timeout=90s", "./tests",
                "-run", "^Test(" + pattern + ")$"], check=True, timeout=120)
if case == "all":
    subprocess.run(["make", "aws-test"], check=True, timeout=180)
