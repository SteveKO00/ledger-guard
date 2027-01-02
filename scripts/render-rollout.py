"""Explicit, SHA-pinned deploy or operator-selected rollback for the free demo."""
import argparse
import json
import os
import re
import subprocess
import time
import urllib.request

BRANCH = "feature/8-render-wallet-demo"
ORIGIN = "https://ledger-guard-wallet-demo.onrender.com"
REPO = "https://github.com/SteveKO00/ledger-guard"


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


def require(condition, reason):
    if not condition:
        raise SystemExit(reason)


def read(url, data=None, headers=None):
    request = urllib.request.Request(url, headers=headers or {},
                                    data=json.dumps(data).encode() if data else None)
    with urllib.request.build_opener(NoRedirect()).open(request,timeout=80) as response:
        payload = response.read(1_000_000)
        return json.loads(payload) if payload else {}


def git(*args):
    return subprocess.check_output(["git",*args],text=True).strip()


def smoke(storage):
    data = read(ORIGIN+"/demo/health")
    require(data.get("ready") and data.get("storage")==storage,"Unexpected readiness or storage mode")
    spec = read(ORIGIN+"/openapi.json")
    require("post" in spec["paths"]["/v1/transfers"],"Transfer contract missing")
    print("Public readiness, storage and contract passed:", storage)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("action",choices=("verify","deploy","rollback"))
    parser.add_argument("--storage",choices=("temporary","neon"),required=True)
    parser.add_argument("--target",help="Previously verified compatible deploy ID for rollback")
    args = parser.parse_args()
    token = os.environ.pop("RENDER_API_KEY", "")
    if args.action=="verify":
        return smoke(args.storage)
    service = os.getenv("RENDER_SERVICE_ID","")
    require(token and re.fullmatch("srv-[a-z0-9]+",service),"Missing Render operator settings")

    def render(path, payload=None):
        return read("https://api.render.com/v1/services/"+service+path,payload,
                    {"Authorization":"Bearer "+token,"Content-Type":"application/json"})

    config = render("")
    require(config["repo"].removesuffix(".git")==REPO and config["branch"]==BRANCH
            and config["serviceDetails"]["url"]==ORIGIN and config["serviceDetails"]["plan"]=="free"
            and config.get("autoDeploy")=="no","Wrong service, plan, branch or automatic deploy mode")
    if args.action=="deploy":
        require(not git("status","--porcelain") and git("branch","--show-current")==BRANCH,"Use a clean demo checkout")
        sha = git("rev-parse","HEAD")
        require(git("ls-remote",REPO,"refs/heads/"+BRANCH).split()[0]==sha,"Remote head changed")
        subprocess.run(["make","demo","test"],check=True)
        subprocess.run(["go","vet","./..."],check=True)
        subprocess.run(["bash","scripts/render-restart.sh"],check=True)
        require(not git("status","--porcelain") and git("rev-parse","HEAD")==sha,"Checkout changed during checks")
        result = render("/deploys",{"commitId":sha})
    else:
        require(re.fullmatch("dep-[a-z0-9]+",args.target or ""),"Supply a compatible verified deploy ID")
        target = render("/deploys/"+args.target)
        sha = target["commit"]["id"]
        require(re.fullmatch("[0-9a-f]{40}",sha) and target["status"]=="deactivated","Invalid rollback candidate")
        for path in ("migrations","deploy/render/boot.py"):
            require(git("rev-parse",sha+":"+path)==git("rev-parse","HEAD:"+path),"Incompatible schema or bootstrap")
        require("boot.py" in git("show",sha+":deploy/render/Dockerfile"),"Disposable entrypoint refused")
        result = render("/rollback",{"deployId":args.target})
    deploy_id = result.get("id","")
    require(re.fullmatch("dep-[a-z0-9]+",deploy_id),"Check status in Render before retrying")
    for _ in range(90):
        state = render("/deploys/"+deploy_id)
        if state["status"]=="live":
            require(state["commit"]["id"]==sha,"Wrong commit")
            return smoke(args.storage)
        require(state["status"] in ("created","queued","build_in_progress","pre_deploy_in_progress","update_in_progress"),
                "Deployment did not become live. Inspect Render Events.")
        time.sleep(8)
    raise SystemExit("Timed out. Inspect Render Events before retrying.")


if __name__=="__main__":
    main()
