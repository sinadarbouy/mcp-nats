#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${root}"

schema_url="https://static.modelcontextprotocol.io/schemas/2025-12-11/server.schema.json"
venv_dir="${MCP_SCHEMA_VENV:-/tmp/mcp-schema-venv}"
schema_file="${MCP_SCHEMA_FILE:-/tmp/server.schema.json}"
jsonschema_version="4.26.0"

python3 -m venv "${venv_dir}"
"${venv_dir}/bin/pip" install --quiet "jsonschema==${jsonschema_version}"
curl --fail --location --silent --show-error \
  --output "${schema_file}" \
  "${schema_url}"

"${venv_dir}/bin/python" - "${schema_file}" <<'PY'
import json
import sys
from jsonschema import Draft7Validator

schema_file = sys.argv[1]

with open("server.json", encoding="utf-8") as fh:
    server = json.load(fh)
with open(schema_file, encoding="utf-8") as fh:
    schema = json.load(fh)

description = server.get("description", "")
if not description or len(description) > 100:
    raise SystemExit(
        f"server.json description must be 1-100 characters, got {len(description)}"
    )

validator = Draft7Validator(schema)
errors = sorted(validator.iter_errors(server), key=lambda err: list(err.path))
if errors:
    for err in errors:
        path = ".".join(str(part) for part in err.path) or "<root>"
        print(f"{path}: {err.message}")
    raise SystemExit(1)

print("server.json is valid against the 2025-12-11 schema")
PY
