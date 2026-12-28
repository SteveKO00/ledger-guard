"""Check the OpenAPI contract and route coverage using the runner's PyYAML."""
import json
import re
from pathlib import Path

import yaml


class UniqueLoader(yaml.SafeLoader):
    pass


def unique_mapping(loader, node):
    result = {}
    for key, value in node.value:
        name = loader.construct_object(key)
        if name in result:
            raise ValueError("duplicate YAML key: " + str(name))
        result[name] = loader.construct_object(value)
    return result


UniqueLoader.add_constructor(
    yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG, unique_mapping
)
root = Path(__file__).resolve().parents[1]
spec = yaml.load((root / "schemas/openapi.yaml").read_text(), Loader=UniqueLoader)
assert spec["openapi"] == "3.1.0"
schemes = spec["components"]["securitySchemes"]
assert set(schemes) == {"clientKey", "bearerSession", "browserSession"}


def walk(value):
    if isinstance(value, dict):
        if "$ref" in value:
            ref = value["$ref"]
            if ref.startswith("#/"):
                target = spec
                for part in ref[2:].split("/"):
                    target = target[part.replace("~1", "/").replace("~0", "~")]
            else:
                json.loads((root / "schemas" / ref).read_text())
        if "security" in value:
            for requirement in value["security"]:
                assert set(requirement) <= set(schemes)
        for item in value.values():
            walk(item)
    elif isinstance(value, list):
        for item in value:
            walk(item)


walk(spec)
routes = set(re.findall(r'HandleFunc\("(GET|POST) (/v1/[^"]+)"', (
    root / "internal/transport/http.go").read_text()))
documented = {(method.upper(), path) for path, methods in spec["paths"].items()
              for method in methods if method in {"get", "post"}}
assert routes == documented, (routes - documented, documented - routes)
for method, path in documented:
    operation = spec["paths"][path][method.lower()]
    assert operation["responses"]
    assert all(re.fullmatch(r"[1-5][0-9]{2}", status)
               for status in operation["responses"])
print("OpenAPI YAML, unique keys, references, security names and route coverage passed")
