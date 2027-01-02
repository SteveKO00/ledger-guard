"""Exercise real API and edge processes, non-superuser DDL and PG restarts."""
import http.client
from http.cookies import SimpleCookie
import json
import os
from pathlib import Path
import secrets
import subprocess
import tempfile
import time
import boot

root = Path(os.environ["PGDATA"]).parent
pg = {k: os.environ[k] for k in ["PGHOST","PGPORT","PGUSER","PGDATABASE","PGPASSWORD"]}
host = "demo.onrender.com"


def call(cookies, path, status=200, body=None, **extra):
    h = {"Host":host, "Origin":"https://"+host, "X-LG-Browser":"1",
         "Content-Type":"application/json", **extra}
    if cookies:
        h["Cookie"] = "; ".join(k+"="+v for k,v in cookies.items())
    c = http.client.HTTPConnection("127.0.0.1", 10000, timeout=10)
    c.request("GET" if body is None else "POST", path,
              json.dumps(body) if isinstance(body, dict) else body, h)
    r = c.getresponse()
    payload = r.read()
    assert r.status == status, (path.split("/")[1],r.status)
    for name,value in r.getheaders():
        if name.lower()=="set-cookie":
            parsed = SimpleCookie(value)
            for k,v in parsed.items():
                assert v["httponly"] and v["secure"] and v["samesite"]=="Strict"
                cookies[k] = v.value
    c.close()
    return json.loads(payload) if payload else {}


def start():
    d = Path(tempfile.mkdtemp(dir=root))
    boot.provision(d,pg)
    env = {k:v for k,v in os.environ.items() if k not in ("PGPASSWORD","PGUSER","PGDATA")}
    env.update(LG_SOCKET=str(d),RENDER_EXTERNAL_HOSTNAME=host,PORT="10000",
               DEMO_RECIPIENT=(d/"client.env").read_text().strip()[2:])
    api = subprocess.Popen([root/"api","--lab-defaults"],env=env)
    edge = subprocess.Popen([root/"edge"],env=env,stdin=subprocess.PIPE)
    edge.stdin.write((d/"admin.key").read_bytes()+(d/"tour.key").read_bytes())
    edge.stdin.close()
    for _ in range(50):
        try:
            if call({},"/demo/health")["ready"]:
                return [api,edge]
        except (OSError,AssertionError):
            time.sleep(.1)
    stop([api,edge])
    raise RuntimeError("startup failed")


def stop(servers):
    for proc in servers:
        proc.terminate()
        proc.wait(timeout=5)


def sql(query):
    return subprocess.check_output(["psql","-XqAtw","-v","ON_ERROR_STOP=1","-c",query],text=True).strip()


def refused():
    try:
        boot.provision(Path(tempfile.mkdtemp(dir=root)),pg)
    except RuntimeError:
        return
    raise AssertionError("unsafe initialization accepted")


for invalid in ("postgres://x:y@localhost/db","postgres://x:y@ep-a-pooler.us.aws.neon.tech/db",
                "postgres://x:y@ep-a.us.aws.neon.tech/db?sslmode=disable"):
    try:
        boot.parse_url(invalid)
    except ValueError:
        continue
    raise AssertionError("unsafe URL")
sql("CREATE TABLE unrelated(id int)")
refused()
assert sql("SELECT count(*) FROM pg_roles WHERE rolname='lg_api'")=="0"
sql("DROP TABLE unrelated")
boot.provision(Path(tempfile.mkdtemp(dir=root)),pg)
assert sql("SELECT activation_pending FROM lg_demo_config")=="f"
sql("ALTER ROLE lg_api NOLOGIN")
refused()
assert sql("SELECT rolcanlogin FROM pg_roles WHERE rolname='lg_api'")=="f"
# Simulate a lost connection between migration and first activation.
sql("UPDATE lg_demo_config SET activation_pending=true")
servers = start()
try:
    assert sql("SELECT activation_pending FROM lg_demo_config")=="f"
    manual,guest = {},{}
    login = dict(username="qa_"+secrets.token_hex(8),password=secrets.token_hex(20))
    dest = call(manual,"/v1/auth/register",201,login)["account_id"]
    v = call(guest,"/demo/start",201,"")
    assert set(guest)=={"lg_session","__Host-lg_tour"}
    call(guest,"/v1/clearing/"+v["wallet"]+"/"+v["request"]+"/request",202,
         dict(direction="deposit",amount_vnd="100000"))
    stop(servers)
    servers = start()
    assert call(guest,"/demo/session")==v
    call(guest,"/demo/approve",200,"",**{"X-LG-Request":v["request"]})
    body = dict(source_account_id=v["wallet"],destination_account_id=dest,amount_vnd=25000,currency="VND")
    key = {"Idempotency-Key":v["transfer"]}
    posted = call(guest,"/v1/transfers",201,body,**key)
    stop(servers)
    subprocess.run(["pg_ctl","-m","fast","-w","restart","-l",str(root/"server.log")],check=True)
    servers = start()
    assert call(guest,"/demo/session")==v
    assert call(guest,"/v1/transfers",201,body,**key)==posted
    rows = call(guest,"/v1/transfers")["items"]
    assert len(rows)==1 and rows[0]["transfer_id"]==posted["transfer_id"]
    assert call(guest,"/v1/wallets")["wallets"][0]["balance_vnd"]=="75000"
    call(manual,"/v1/auth/login",200,login)
    assert call(manual,"/v1/wallets")["wallets"][0]["balance_vnd"]=="25000"
    old = guest.copy()
    call(guest,"/v1/auth/reset",200,"")
    assert not any(guest.values())
    stop(servers)
    servers = start()
    call(old,"/demo/session",401)
    assert sql("SELECT count(*) FROM drift")=="0"
    assert sql("SELECT count(*) FROM entries")== "4"
    assert sql("SELECT count(*) FROM clients WHERE role='admin'")=="1"
    print("restart PASS pending=1 posted=1 replay=1 history=1 balances=75000/25000 drift=0 revoked=1")
finally:
    stop(servers)
sql("UPDATE lg_demo_config SET version='incompatible'")
refused()
print("foreign schema and incompatible version refused")
