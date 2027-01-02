"""Real Chromium over local TLS, real built container, no external service."""
import http.client
import http.server
import os
from pathlib import Path
import ssl
import subprocess
import tempfile
import threading
import time

from selenium import webdriver
from selenium.webdriver.chrome.options import Options
from selenium.webdriver.chrome.service import Service
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait

HOST = "demo.onrender.com"
URL = "https://" + HOST

class Relay(http.server.BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass
    def do_GET(self):
        self.relay()
    def do_POST(self):
        self.relay()
    def relay(self):
        # Forward the browser Host and Origin unchanged. Never synthesize them.
        headers = {k: v for k, v in self.headers.items()
                   if k.lower() not in ("connection", "transfer-encoding")}
        body = self.rfile.read(int(self.headers.get("Content-Length", "0")))
        conn = http.client.HTTPConnection("127.0.0.1", 10000, timeout=10)
        try:
            conn.request(self.command, self.path, body, headers)
            res = conn.getresponse()
            data = res.read()
            self.send_response(res.status)
            for k, v in res.getheaders():
                if k.lower() not in ("connection", "transfer-encoding", "content-length", "server", "date"):
                    self.send_header(k, v)
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)
        finally:
            conn.close()

with tempfile.TemporaryDirectory() as tmp:
    cert, key = Path(tmp)/"cert.pem", Path(tmp)/"key.pem"
    subprocess.run(["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes",
                    "-days", "1", "-subj", "/CN="+HOST, "-addext",
                    "subjectAltName=DNS:"+HOST, "-keyout", str(key), "-out", str(cert)],
                   check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    pin = subprocess.check_output(
        "openssl x509 -in "+str(cert)+" -pubkey -noout | openssl pkey -pubin -outform DER | openssl dgst -sha256 -binary | openssl base64 -A",
        shell=True, text=True).strip()
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Relay)
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    ctx.load_cert_chain(cert, key)
    server.socket = ctx.wrap_socket(server.socket, server_side=True)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    opts = Options()
    opts.add_argument("--headless=new")
    opts.add_argument("--disable-dev-shm-usage")
    opts.add_argument("--no-proxy-server")
    opts.add_argument("--host-resolver-rules=MAP "+HOST+" 127.0.0.1:"+str(server.server_port))
    opts.add_argument("--ignore-certificate-errors-spki-list="+pin)
    opts.add_experimental_option("mobileEmulation", {"deviceMetrics":{"width":390,"height":844,"pixelRatio":2}})
    # The exact ephemeral certificate is trusted only for this test browser.
    with webdriver.Chrome(service=Service(os.environ.get("CHROMEDRIVER", "/usr/bin/chromedriver")), options=opts) as d:
        wait = WebDriverWait(d, 20)
        def visible(name):
            return wait.until(lambda _: (e if (e:=d.find_element(By.ID,name)).is_displayed() and e.is_enabled() else False))
        def click(name):
            time.sleep(1.3)
            visible(name).click()
        def balance(expected):
            def matches(_):
                parts = d.find_element(By.ID, "balance").text.split()
                return bool(parts) and parts[0].replace(".", "") == expected
            wait.until(matches, message="Expected synthetic balance "+expected)
        d.get(URL+"/demo")
        click("start")
        balance("0")
        assert d.execute_script("return isSecureContext && document.cookie === ''")
        cookies = d.get_cookies()
        assert {c["name"] for c in cookies} >= {"lg_session","__Host-lg_tour"}
        assert all(c["secure"] and c["httpOnly"] and c["sameSite"]=="Strict" for c in cookies)
        click("fund")
        visible("review")
        balance("0")
        click("review")
        click("approve")
        visible("back")
        balance("100000")
        click("back")
        click("send")
        visible("replay")
        balance("75000")
        time.sleep(1.3)
        d.refresh()
        visible("replay")
        click("replay")
        wait.until(lambda _: "1 giao dịch chuyển đi" in d.find_element(By.ID,"status").text)
        balance("75000")
        assert d.execute_script("return document.documentElement.scrollWidth <= document.documentElement.clientWidth")
        assert d.execute_script("window.probe=0;const s=document.createElement('script');s.textContent='window.probe=1';document.body.append(s);return window.probe") == 0
        click("end")
        visible("start")
        assert not d.get_cookie("lg_session")
        print("render_https_browser=1 secure_context=1 scoped_funding=1 reload_replay=1 mobile=1 csp=1 logout=1 balance=75000")
    server.shutdown()
