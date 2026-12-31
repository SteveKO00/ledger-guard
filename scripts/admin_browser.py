"""Real Chromium, real loopback API and disposable PostgreSQL. No browser mocks."""
import hashlib
import http.client
import json
import os
from pathlib import Path
import subprocess
from time import sleep
from uuid import uuid4

from selenium import webdriver
from selenium.webdriver.chrome.options import Options
from selenium.webdriver.chrome.service import Service
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait

root = Path(os.environ["LG_SOCKET"])
assert os.environ["PGDATABASE"] == "ledger" and (root / "data/postmaster.pid").exists()
url = "http://127.0.0.1:8080"

def sql(query):
    return subprocess.check_output(["psql", "-XAt", "-v", "ON_ERROR_STOP=1", "-c", query],
                                   text=True, timeout=15).strip()

def auth(path, key, status, body=None):
    conn = http.client.HTTPConnection("127.0.0.1", 8080, timeout=5)
    try:
        conn.request("POST", path, json.dumps(body) if body is not None else "",
                     {"X-API-Key": key, "Content-Type": "application/json"})
        res = conn.getresponse()
        assert res.status == status, res.status
        return json.load(res)
    finally:
        conn.close()

def principal(role):
    actor, key = str(uuid4()), uuid4().hex + uuid4().hex
    digest = hashlib.sha256(key.encode()).hexdigest()
    sql(f"INSERT INTO clients(id,key_digest,role) VALUES('{actor}','{digest}','{role}')")
    return actor, key

subprocess.run(["go", "run", "./cmd/lg", "seed"], check=True, timeout=40, stdout=subprocess.DEVNULL)
subprocess.run(["go", "build", "-o", str(root / "browser-api"), "./cmd/api"], check=True, timeout=60)
fixture = dict(line.split("=", 1) for line in (root / "client.env").read_text().splitlines())
maker, maker_key = principal("admin")
checker, checker_key = principal("admin")
auditor, auditor_key = principal("auditor")
env = {k: v for k, v in os.environ.items() if not k.startswith("LG_") and k != "PGPASSWORD"}
env["LG_SOCKET"] = str(root)
with subprocess.Popen([root / "browser-api", "--lab-defaults"], env=env) as api:
    try:
        for _ in range(100):
            if api.poll() is not None:
                raise RuntimeError("API exited")
            conn = http.client.HTTPConnection("127.0.0.1", 9091, timeout=1)
            try:
                conn.request("GET", "/ready")
                if conn.getresponse().status == 200:
                    break
            except OSError:
                pass
            finally:
                conn.close()
            sleep(.1)
        else:
            raise RuntimeError("API unavailable")
        wallet = fixture["A"]
        rid = str(uuid4())
        clearing = f"/v1/clearing/{wallet}/{rid}/"
        body = {"direction": "deposit", "amount_vnd": "400000"}
        auth(clearing + "request", fixture["LG_KEY"], 202, body)
        auth(clearing + "approve", auditor_key, 403, body)
        opts = Options()
        opts.add_argument("--headless=new")
        opts.add_argument("--disable-dev-shm-usage")
        opts.add_argument("--window-size=1280,900")
        # Use the runner's installed Chrome and matching driver, no runtime download.
        with webdriver.Chrome(service=Service(os.environ["CHROMEDRIVER"]), options=opts) as driver:
            wait = WebDriverWait(driver, 15)
            def live(role):
                wait.until(lambda d: "Live data · " + role in d.find_element(By.ID, "status").text)
            def connect(key, role):
                driver.find_element(By.ID, "key").send_keys(key)
                driver.find_element(By.CSS_SELECTOR, "#login button").click()
                live(role)
            def nav(name, role="admin"):
                driver.find_element(By.XPATH, f"//nav/button[normalize-space()='{name}']").click()
                live(role)
            def action(label, row_id):
                row = wait.until(lambda d: d.find_element(By.XPATH, f"//tr[td[normalize-space()='{row_id}']]"))
                row.find_element(By.XPATH, f".//button[normalize-space()='{label}']").click()
                wait.until(lambda d: d.switch_to.alert).accept()
                live("admin")
            driver.get(url + "/admin")
            connect(auditor_key, "auditor")
            nav("clearing", "auditor")
            assert not driver.find_elements(By.CSS_SELECTOR, "#records button")
            driver.find_element(By.ID, "logout").click()
            connect(maker_key, "admin")
            nav("clearing")
            action("approve", rid)
            wait.until(lambda d: sql(f"SELECT count(*) FROM clearing_reviews WHERE request_id='{rid}' AND approved") == "1")
            assert sql(f"SELECT risk_observe('clearing','{rid}')") == "t"
            alert = sql(f"SELECT id FROM risk_alerts WHERE source_id='{rid}'")
            nav("risk")
            action("escalate", alert)
            wait.until(lambda d: sql(f"SELECT count(*) FROM risk_reviews WHERE alert_id='{alert}' AND disposition='escalate'") == "1")
            action("Request investigation freeze", alert)
            req = wait.until(lambda d: sql(f"SELECT id FROM investigation_requests WHERE alert_id='{alert}'"))
            assert sql(f"SELECT frozen FROM accounts WHERE id='{wallet}'") == "f"
            driver.find_element(By.ID, "logout").click()
            connect(checker_key, "admin")
            nav("investigations")
            action("approve", req)
            wait.until(lambda d: sql(f"SELECT frozen FROM accounts WHERE id='{wallet}'") == "t")
            nav("overview")
            assert "drift" in driver.find_element(By.ID, "records").text
            assert sql("SELECT count(*) FROM drift") == "0"
            # CSP must reject dynamically inserted inline scripts.
            assert driver.execute_script("window.__lgProbe=0; const s=document.createElement('script'); s.textContent='window.__lgProbe=1'; document.body.append(s); return window.__lgProbe") == 0
            assert driver.execute_script("return localStorage.length+sessionStorage.length") == 0
            sql(f"UPDATE clients SET active=false WHERE id='{checker}'")
            driver.find_element(By.XPATH, "//nav/button[normalize-space()='wallets']").click()
            wait.until(lambda d: d.find_element(By.ID, "status").text == "Access cleared")
            assert not driver.find_element(By.ID, "records").text
            assert not driver.find_elements(By.CSS_SELECTOR, "#nav button")
            print("admin_browser=1 clearing=1 risk=1 investigation=1 auditor_readonly=1 csp=1 credential_clear=1 drift=0")
    finally:
        api.terminate()
        api.wait(timeout=5)
