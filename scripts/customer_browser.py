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
        opts = Options()
        opts.add_argument("--headless=new")
        opts.add_argument("--disable-dev-shm-usage")
        opts.add_argument("--window-size=390,844")
        opts.add_experimental_option("mobileEmulation", {"deviceMetrics": {"width": 390, "height": 844, "pixelRatio": 2}})
        with webdriver.Chrome(service=Service(os.environ["CHROMEDRIVER"]), options=opts) as driver:
            wait = WebDriverWait(driver, 20)
            def element(name):
                return driver.find_element(By.ID, name)
            def status(text):
                wait.until(lambda d: text in element("status").text and element("login").is_enabled(), message="Expected wallet state: " + text)
            def fill(name, value):
                element(name).clear()
                element(name).send_keys(value)
            def submit(form):
                driver.find_element(By.CSS_SELECTOR, "#" + form + " button").click()
            password = "synthetic wallet passphrase"
            new_password = "synthetic rotated passphrase"
            username = "wallet_" + uuid4().hex[:12]
            driver.get(url + "/wallet")
            wait.until(lambda d: element("auth").is_displayed())
            fill("username", username)
            fill("password", password)
            element("register").click()
            status("Registered.")
            fill("password", password)
            element("login").click()
            status("Live wallet data")
            wallet = element("source").get_attribute("value")
            assert wallet not in (fixture["A"], fixture["B"])
            assert "0 VND" in element("balances").text
            assert fixture["A"] not in element("balances").text
            cookie = driver.get_cookie("lg_session")
            assert cookie["secure"] and cookie["httpOnly"] and cookie["sameSite"] == "Strict"
            assert driver.execute_script("return document.cookie") == ""
            # Missing custom header rejects cookie-authenticated mutation.
            code = driver.execute_async_script("const done=arguments[0];fetch('/v1/auth/logout',{method:'POST'}).then(r=>done(r.status)).catch(()=>done(0))")
            assert code == 401
            fill("funding", "1000")
            submit("clearing")
            status("Request submitted")
            rid = sql(f"SELECT id FROM clearing_requests WHERE wallet='{wallet}' AND direction='deposit'")
            auth(f"/v1/clearing/{wallet}/{rid}/approve", maker_key, 200, {"direction":"deposit","amount_vnd":"1000"})
            element("refresh").click()
            status("Live wallet data")
            assert "1000 VND" in element("balances").text
            # A real second tab holds the exact operation lock while the first submits.
            first_tab = driver.current_window_handle
            driver.switch_to.new_window("tab")
            driver.get(url + "/wallet")
            status("Live wallet data")
            driver.execute_async_script("""const wallet=arguments[0],done=arguments[1];crypto.subtle.digest('SHA-256',new TextEncoder().encode(wallet+':transfer')).then(hash=>{const key='lg.intent.v1.'+Array.from(new Uint8Array(hash),b=>b.toString(16).padStart(2,'0')).join('');navigator.locks.request(key,()=>new Promise(resolve=>{window.releaseWalletLock=resolve;done(true)}))})""", wallet)
            second_tab = driver.current_window_handle
            driver.switch_to.window(first_tab)
            fill("destination", fixture["B"])
            fill("amount", "125")
            submit("transfer")
            status("Another tab is processing")
            assert sql(f"SELECT count(*) FROM transfers WHERE source='{wallet}'") == "0"
            driver.switch_to.window(second_tab)
            driver.execute_script("window.releaseWalletLock()")
            driver.close()
            driver.switch_to.window(first_tab)
            # Simulate a committed request whose response never reached the UI:
            # intercept only the response in browser JS, keep the real API call.
            driver.execute_script("""const original=window.fetch;window.fetch=async(...args)=>{const r=await original(...args);if(args[0]==='/v1/transfers'&&args[1].method==='POST'){await r.text();throw Error('Synthetic lost response')}return r}""")
            fill("destination", fixture["B"])
            fill("amount", "125")
            submit("transfer")
            status("Synthetic lost response")
            assert sql(f"SELECT count(*) FROM transfers WHERE source='{wallet}'") == "1"
            assert driver.execute_script("return Object.keys(localStorage).length===1 && !Object.keys(localStorage)[0].includes(arguments[0])", wallet)
            driver.refresh()
            status("Live wallet data")
            fill("destination", fixture["B"])
            fill("amount", "125")
            submit("transfer")
            status("Transfer posted")
            assert sql(f"SELECT count(*) FROM transfers WHERE source='{wallet}'") == "1"
            assert "875 VND" in element("balances").text
            assert fixture["B"] in element("history").text
            assert driver.execute_script("return localStorage.length") == 0
            driver.find_element(By.CSS_SELECTOR, "#direction option[value=withdrawal]").click()
            fill("funding", "75")
            submit("clearing")
            status("Request submitted")
            rid = sql(f"SELECT id FROM clearing_requests WHERE wallet='{wallet}' AND direction='withdrawal'")
            auth(f"/v1/clearing/{wallet}/{rid}/approve", maker_key, 200, {"direction":"withdrawal","amount_vnd":"75"})
            element("refresh").click()
            status("Live wallet data")
            assert "800 VND" in element("balances").text
            dimensions = driver.execute_script("""return {viewport:document.documentElement.clientWidth,scroll:document.documentElement.scrollWidth,inner:window.innerWidth,overflow:Array.from(document.querySelectorAll('body *')).filter(e=>e.getBoundingClientRect().right>document.documentElement.clientWidth+1).map(e=>e.tagName).slice(0,12)}""")
            assert dimensions["viewport"] == 390, dimensions
            assert dimensions["scroll"] <= dimensions["viewport"] and dimensions["inner"] == dimensions["viewport"], dimensions
            fill("old", password)
            fill("new", new_password)
            submit("rotate")
            status("Password changed.")
            assert driver.get_cookie("lg_session") is None
            fill("username", username)
            fill("password", new_password)
            element("login").click()
            status("Live wallet data")
            element("logout").click()
            status("Signed out")
            assert driver.get_cookie("lg_session") is None
            assert not element("wallet").is_displayed()
            assert sql("SELECT count(*) FROM drift") == "0"
            print("customer_browser=1 registration=1 secure_cookie=1 csrf_denial=1 ownership=1 deposit=1 transfer=1 reload_replay=1 cross_tab_lock=1 hashed_retry_scope=1 withdrawal=1 history=1 password_rotation=1 logout=1 mobile=1 drift=0")
    finally:
        api.terminate()
        api.wait(timeout=5)
