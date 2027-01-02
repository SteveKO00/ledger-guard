"""Synthetic HTTP smoke against the built container; no public TLS or provider claims."""
import http.client
from http.cookies import SimpleCookie
import json
import time

host = "demo.onrender.com"

def call(jar, path, expected, body=None, extra=None):
    time.sleep(.35)
    headers = {"Host": host, "Origin": "https://" + host, "X-LG-Browser": "1"}
    if jar:
        headers["Cookie"] = "; ".join(k + "=" + v for k, v in jar.items())
    if isinstance(body, dict):
        body = json.dumps(body)
        headers["Content-Type"] = "application/json"
    headers.update(extra or {})
    conn = http.client.HTTPConnection("127.0.0.1", 10000, timeout=10)
    try:
        conn.request("GET" if body is None else "POST", path, body, headers)
        res = conn.getresponse()
        data = res.read()
        assert res.status == expected, (path.split("/")[1], res.status, expected)
        for name, value in res.getheaders():
            if name.lower() == "set-cookie":
                for k, v in SimpleCookie(value).items():
                    assert v["secure"] and v["httponly"] and v["samesite"] == "Strict"
                    jar[k] = v.value
        return json.loads(data) if data and "application/json" in res.getheader("Content-Type", "") else None
    finally:
        conn.close()

a, b = {}, {}
v = call(a, "/demo/start", 201, "")
w = call(b, "/demo/start", 201, "")
assert v["wallet"] != w["wallet"]
path = "/v1/clearing/" + v["wallet"] + "/" + v["request"] + "/request"
call(a, path, 202, {"direction": "deposit", "amount_vnd": "100000"})
assert call(a, "/v1/wallets", 200)["wallets"][0]["balance_vnd"] == "0"
call(b, "/demo/approve", 409, "", {"X-LG-Request": v["request"]})
call(a, "/demo/approve", 403, "", {"Origin": "https://foreign.invalid", "X-LG-Request": v["request"]})
call(a, "/demo/approve", 200, "", {"X-LG-Request": v["request"]})
body = {"source_account_id": v["wallet"], "destination_account_id": v["recipient"], "amount_vnd": 25000, "currency": "VND"}
key = {"Idempotency-Key": v["transfer"]}
posted = call(a, "/v1/transfers", 201, body, key)
assert call(a, "/v1/transfers", 201, body, key) == posted
assert len(call(a, "/v1/transfers", 200)["items"]) == 1
assert call(a, "/v1/wallets", 200)["wallets"][0]["balance_vnd"] == "75000"
assert call(b, "/v1/wallets", 200)["wallets"][0]["balance_vnd"] == "0"
for path in ("/metrics", "/ready", "/v1/admin/summary"):
    call(a, path, 404)
print("render_container=1 scoped_funding=1 foreign_origin_denied=1 cross_session_denied=1 replay=1 balance=75000")
