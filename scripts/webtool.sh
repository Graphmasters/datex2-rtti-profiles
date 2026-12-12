#!/usr/bin/env bash
# Builds the profile with the REST API of the DATEX II webtool (https://webtool.datex2.eu),
# the same API its wizard uses. Needs curl, unzip and python3.
#
#   scripts/webtool.sh rrp <outdir>                    binding RRPs + location profiles -> <outdir>/selection-rrp.sel,
#                                                      optional RRPs + location profiles -> <outdir>/selection-rrp-optional.sel
#   scripts/webtool.sh generate <selection.sel> <outdir>  upload a selection -> <outdir>/{xsd,json}, <outdir>/selection.sel
#   scripts/webtool.sh whole-model <outdir>            the whole v3.7 model -> <outdir>/{xsd,json}
set -euo pipefail
api="https://webtool.datex2.eu/api/v1/workspaces"
model_v37=1409 # "V3.7 DATEX II" in wizard step 1
# Wizard step 3. Binding RRPs, whose classes, members and mandatory fields the profile keeps:
# RRP "B: RTTI: Delegated Regulation (EU) 962/2015" / Situation: Roadworks, Lane closures, Road
# closures, Bridge closures, Temporary traffic management measures.
rrp="[1235,1232,1230,1240,1231]"
# Optional RRPs, whose classes and members the profile keeps but not their mandatory fields:
# RRP "B: RTTI" / Situation: Accidents and incidents, Traffic queues, Poor road conditions, Weather
# conditions affecting road surface and visibility;
# RRP "C: SRTI: Delegated Regulation (EU) 886/2013" / Situation: Temporary slippery road; Animal,
# people, obstacles, debris on the road; Unprotected accident area; Short-term road works; Reduced
# visibility; Wrong-way driver; Unmanaged blockage of a road; Exceptional weather conditions.
rrp_optional="[1241,1234,1236,1233,1227,1228,1229,1242,1243,1244,1245,1246]"
# Wizard step 4: GML LineString, OpenLR Linear, Point by coordinates, OpenLR Point (GeoCoordinate,
# PoiWithAccessPoint, PointAlongLine), GML multipolygon.
locations="[1317,1324,1313,1338,1339,1340,1341,1330]"

json_field() { python3 -c "import json,sys; print(json.load(sys.stdin)[\"$1\"])"; }

new_workspace() {
  curl -sSf -X POST -H 'Content-Type: application/json' \
    -d "{\"profileId\":${model_v37},\"client\":\"gui\",\"loadModel\":false}" "$api" | json_field workspaceId
}

set_profiles() { # ws rrp locations
  curl -sSf -X PUT -H 'Content-Type: application/json' \
    -d "{\"referenceProfileIds\":$2,\"serviceProfileIds\":[],\"locationProfileIds\":$3}" "$api/$1/profiles" >/dev/null
}

generate() { # ws schemaType(xml|json) outdir
  curl -sSf -X POST -H 'Content-Type: application/json' \
    -d "{\"schemaType\":\"$2\",\"definitions\":true,\"saveSelection\":true,\"exportDataDictionary\":false,\"useOwnSelection\":false,\"exportWordDataDictionary\":false,\"wordProfile\":null,\"wordUseSelection\":false,\"exportExcelDataDictionary\":false,\"excelUseSelection\":false,\"exportXmi\":false}" \
    "$api/$1/generate" >/dev/null
  local tmp
  tmp="$(mktemp -d)"
  curl -sSf "$api/$1/results.zip" -o "$tmp/results.zip"
  unzip -oq "$tmp/results.zip" -d "$tmp/out"
  mkdir -p "$3"
  # The webtool writes CRLF line ends; the repository stores LF.
  for f in "$tmp"/out/DATEXII_3_* "$tmp/out/selection.sel"; do
    [ -f "$f" ] || continue
    tr -d '\r' <"$f" >"$f.lf" && mv "$f.lf" "$f"
  done
  cp "$tmp"/out/DATEXII_3_* "$3/"
  if [ -s "$tmp/out/selection.sel" ] && [ "$(wc -c <"$tmp/out/selection.sel")" -gt 200 ]; then
    cp "$tmp/out/selection.sel" "$3/selection.sel"
  fi
  rm -rf "$tmp"
}

drop_workspace() { curl -sS -X DELETE "$api/$1" >/dev/null || true; }

cmd="${1:-}"
case "$cmd" in
  rrp)
    out="${2:?outdir}"
    for part in "selection-rrp.sel:$rrp" "selection-rrp-optional.sel:$rrp_optional"; do
      ws="$(new_workspace)"
      trap 'drop_workspace "$ws"' EXIT
      set_profiles "$ws" "${part#*:}" "$locations"
      generate "$ws" xml "$out/tmp"
      mv "$out/tmp/selection.sel" "$out/${part%%:*}"
      rm -rf "$out/tmp"
      drop_workspace "$ws"
      trap - EXIT
    done
    ;;
  generate)
    sel="${2:?selection.sel}"
    out="${3:?outdir}"
    ws="$(new_workspace)"
    trap 'drop_workspace "$ws"' EXIT
    curl -sSf -X PUT -F "file=@${sel};filename=selection.sel" "$api/$ws/files/selection" >/dev/null
    set_profiles "$ws" "[]" "[]"
    generate "$ws" xml "$out/xsd"
    generate "$ws" json "$out/json"
    mv "$out/xsd/selection.sel" "$out/selection.sel"
    rm -f "$out/json/selection.sel"
    ;;
  whole-model)
    out="${2:?outdir}"
    ws="$(new_workspace)"
    trap 'drop_workspace "$ws"' EXIT
    set_profiles "$ws" "[]" "[]"
    curl -sSf -X PUT -H 'Content-Type: application/json' -d '{"wholeModel":true}' "$api/$ws/whole-model" >/dev/null
    generate "$ws" xml "$out/xsd"
    generate "$ws" json "$out/json"
    ;;
  *)
    sed -n '2,9p' "$0"
    exit 2
    ;;
esac
