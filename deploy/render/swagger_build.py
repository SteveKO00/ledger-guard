"""Build a read-only, self-contained subset of the real wallet contract."""
import base64
import hashlib
import json
from pathlib import Path
import sys
import tarfile

import yaml

bundle = Path(sys.argv[1])
pin = "Lt6/Kb0gXmLdiabLhvso4VdJP9V7qJWB0zh0gzeXUV3+CMOTzMmvpJRSXN7EAjfwixwmoi9ezDbLHiexC7lA9A=="
if hashlib.sha512(bundle.read_bytes()).digest() != base64.b64decode(pin):
    raise SystemExit("Swagger UI integrity mismatch")
out = Path(sys.argv[2])
out.mkdir(exist_ok=True)
with tarfile.open(bundle) as archive:
    def asset(name):
        return archive.extractfile("package/"+name).read()
    for name in ("swagger-ui-bundle.js", "swagger-ui.css"):
        (out/name).write_bytes(asset(name))
    (out/"licenses.txt").write_bytes(b"\n".join(asset(n) for n in ("LICENSE","NOTICE","swagger-ui-bundle.js.LICENSE.txt")))

source = yaml.safe_load(Path("schemas/openapi.yaml").read_text())
routes = source["paths"]
transfer = routes["/v1/transfers"]
transfer["post"]["requestBody"]["content"]["application/json"]["schema"] = json.loads(Path("schemas/transfer.v1.json").read_text())
transfer["post"]["summary"] = "Post or safely replay one synthetic transfer"
clearing = routes["/v1/clearing/{wallet}/{request}/{decision}"]["post"]
clearing["summary"] = "Request simulated funding"
clearing["parameters"] = [p for p in clearing["parameters"] if p.get("name")!="decision"]
clearing["parameters"] = [p for p in clearing["parameters"] if p.get("in")=="path"]
spec = {
    "openapi":source["openapi"],
    "info":{"title":"Ledger Guard · Wallet API","version":"10",
            "description":"Read-only reference. Requires a live browser session. Writes require the exact HTTPS Origin and X-LG-Browser header. Only synthetic VND."},
    "paths":{"/v1/wallets":routes["/v1/wallets"],"/v1/transfers":transfer,
             "/v1/clearing/{wallet}/{request}/request":{"post":clearing}},
    "components":{"parameters":{k:source["components"]["parameters"][k] for k in ("browser","key")}}
}
spec["components"]["parameters"]["browser"]["required"] = True
for route in spec["paths"].values():
    if "post" in route:
        route["post"]["parameters"].append({"$ref":"#/components/parameters/browser"})
encoded = json.dumps(spec,ensure_ascii=False)
(out/"openapi.json").write_text(encoded)
(out/"init.js").write_text("SwaggerUIBundle({dom_id:'#swagger',spec:"+encoded+",supportedSubmitMethods:[],validatorUrl:null,queryConfigEnabled:false,defaultModelsExpandDepth:-1});")
