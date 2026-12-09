#!/usr/bin/env bash
# Validates every *.json file below the given directory against the DATEX II v3.7 JSON Schema
# bundled with datex2-xml2json (EUPL-1.2), using its JsonValidator. Needs uv.
# The tool is installed from PyPI into a throw-away environment; nothing of it is kept here.
set -euo pipefail
dir="${1:?usage: $0 <directory>}"
version="0.0.5"
files=()
while IFS= read -r f; do files+=("$f"); done < <(find "$dir" -name '*.json' ! -name '*.report.json' -type f | sort)
if [ "${#files[@]}" -eq 0 ]; then
  echo "no JSON files below $dir" >&2
  exit 1
fi
# DATEX2_XML2JSON_PYTHON: a Python that already has datex2-xml2json installed (skips uv).
if [ -n "${DATEX2_XML2JSON_PYTHON:-}" ]; then
  run=("$DATEX2_XML2JSON_PYTHON" -I -)
else
  run=(uv run --no-project --python 3.12 --with "datex2-xml2json==${version}" python -)
fi
"${run[@]}" "${files[@]}" <<'PY'
import sys
from datex2_xml2json.json_validator import JsonValidator
from datex2_xml2json.util import schema_path

failed = 0
with schema_path("schema/DATEXII_3.7_Profile/DATEXII_3_D2Payload.json") as schema:
    validator = JsonValidator(schema)
    for name in sys.argv[1:]:
        result = validator.validate(name)
        print(f"{'ok  ' if result == 0 else 'FAIL'} {name}")
        failed += result != 0
sys.exit(1 if failed else 0)
PY
