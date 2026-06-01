#!/usr/bin/env bash
set -euo pipefail
BASE="${1:-http://127.0.0.1:8080}"
SUF="${SMOKE_SUFFIX:-$(date +%s)}"

die() { echo "FAIL: $*" >&2; exit 1; }

code() { tail -n1 | sed -n 's/.*HTTP \([0-9]*\)$/\1/p'; }

get_json() {
  python3 -c "import sys,json; print(json.load(sys.stdin)['$1'])"
}

echo "GET /api/people"
R=$(curl -sS -w "\nHTTP %{http_code}" "$BASE/api/people")
[[ "$(echo "$R" | code)" == "200" ]] || die "list people $(echo "$R" | code)"

echo "POST people (dad, mom, kid, s1, s2, gp, gc) suffix=$SUF"
post_person() {
  local req="$1"
  local out code resp
  out=$(curl -sS -w "\n%{http_code}" -X POST "$BASE/api/people" -H 'Content-Type: application/json' -d "$req") || return 1
  code=$(echo "$out" | tail -n1)
  resp=$(echo "$out" | sed '$d')
  [[ "$code" == "201" ]] || { echo "POST /api/people got $code: $resp" >&2; return 1; }
  echo "$resp"
}

DAD=$(post_person "{\"given_name\":\"Dad\",\"family_name\":\"Test$SUF\",\"gender\":1,\"birth_date\":\"1970-01-01T12:00:00.000Z\"}")
DAD_ID=$(echo "$DAD" | get_json "id")
MOM=$(post_person "{\"given_name\":\"Mom\",\"family_name\":\"Test$SUF\",\"gender\":2,\"birth_date\":\"1972-03-15T12:00:00.000Z\"}")
MOM_ID=$(echo "$MOM" | get_json "id")
CHILD=$(post_person "{\"given_name\":\"Kid\",\"family_name\":\"Test$SUF\",\"gender\":1,\"birth_date\":\"2000-06-01T12:00:00.000Z\"}")
CHILD_ID=$(echo "$CHILD" | get_json "id")
S1=$(post_person "{\"given_name\":\"Sib1\",\"family_name\":\"X$SUF\",\"gender\":0}")
S1_ID=$(echo "$S1" | get_json "id")
S2=$(post_person "{\"given_name\":\"Sib2\",\"family_name\":\"X$SUF\",\"gender\":0}")
S2_ID=$(echo "$S2" | get_json "id")
GP=$(post_person "{\"given_name\":\"GP\",\"family_name\":\"Y$SUF\",\"gender\":1,\"birth_date\":\"1975-01-01T12:00:00.000Z\"}")
GP_ID=$(echo "$GP" | get_json "id")
GC=$(post_person "{\"given_name\":\"GC\",\"family_name\":\"Y$SUF\",\"gender\":0,\"birth_date\":\"2005-01-01T12:00:00.000Z\"}")
GC_ID=$(echo "$GC" | get_json "id")

echo "GET /api/people/{id}"
R=$(curl -sS -w "\nHTTP %{http_code}" "$BASE/api/people/$DAD_ID")
[[ "$(echo "$R" | code)" == "200" ]] || die "get person"

echo "PATCH /api/people/{id}"
R=$(curl -sS -X PATCH "$BASE/api/people/$DAD_ID" -H 'Content-Type: application/json' -d '{"notes":"n"}' -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "200" ]] || die "patch"

echo "POST links"
R=$(curl -sS -X POST "$BASE/api/links/spouse" -H 'Content-Type: application/json' \
  -d "{\"person_id\":\"$DAD_ID\",\"other_id\":\"$MOM_ID\"}" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "204" ]] || die "spouse"
R=$(curl -sS -X POST "$BASE/api/links/father-child" -H 'Content-Type: application/json' \
  -d "{\"parent_id\":\"$DAD_ID\",\"child_id\":\"$CHILD_ID\"}" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "204" ]] || die "father"
R=$(curl -sS -X POST "$BASE/api/links/mother-child" -H 'Content-Type: application/json' \
  -d "{\"parent_id\":\"$MOM_ID\",\"child_id\":\"$CHILD_ID\"}" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "204" ]] || die "mother"
R=$(curl -sS -X POST "$BASE/api/links/sibling" -H 'Content-Type: application/json' \
  -d "{\"person_id\":\"$S1_ID\",\"other_id\":\"$S2_ID\"}" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "204" ]] || die "sibling"

echo "GET context + relationships"
R=$(curl -sS -w "\nHTTP %{http_code}" "$BASE/api/people/$CHILD_ID/context")
[[ "$(echo "$R" | code)" == "200" ]] || die "context"
R=$(curl -sS -w "\nHTTP %{http_code}" "$BASE/api/relationships")
[[ "$(echo "$R" | code)" == "200" ]] || die "relationships"

echo "GEDCOM export + import"
curl -sS -o /tmp/smoke.ged -w "export %{http_code}\n" "$BASE/api/gedcom/export"
HTTP=$(curl -sS -o /tmp/imp.json -w "%{http_code}" -X POST "$BASE/api/gedcom/import" -H 'Content-Type: text/plain' --data-binary @/tmp/smoke.ged)
[[ "$HTTP" == "200" ]] || die "import http $HTTP"
python3 <<'PY'
import json
with open("/tmp/imp.json") as f:
    d = json.load(f)
assert d["people_created"] >= 7, d
assert d["spouse_links"] >= 1, d
assert d["parent_links"] >= 2, d
print("import stats ok:", d)
PY

echo "DELETE links + person"
R=$(curl -sS -X DELETE "$BASE/api/links/spouse" -H 'Content-Type: application/json' \
  -d "{\"person_id\":\"$DAD_ID\",\"other_id\":\"$MOM_ID\"}" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "204" ]] || die "unlink spouse"
R=$(curl -sS -X DELETE "$BASE/api/links/sibling" -H 'Content-Type: application/json' \
  -d "{\"person_id\":\"$S1_ID\",\"other_id\":\"$S2_ID\"}" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "204" ]] || die "unlink sibling"
R=$(curl -sS -X DELETE "$BASE/api/links/parent-child" -H 'Content-Type: application/json' \
  -d "{\"parent_id\":\"$GP_ID\",\"child_id\":\"$GC_ID\"}" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "204" ]] || die "unlink pc"
R=$(curl -sS -X DELETE "$BASE/api/links/father-child" -H 'Content-Type: application/json' \
  -d "{\"parent_id\":\"$DAD_ID\",\"child_id\":\"$CHILD_ID\"}" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "204" ]] || die "unlink father"
R=$(curl -sS -X DELETE "$BASE/api/links/mother-child" -H 'Content-Type: application/json' \
  -d "{\"parent_id\":\"$MOM_ID\",\"child_id\":\"$CHILD_ID\"}" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "204" ]] || die "unlink mother"
R=$(curl -sS -X DELETE "$BASE/api/people/$CHILD_ID" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "204" ]] || die "delete person"

echo "POST create (expect 201)"
R=$(curl -sS -X POST "$BASE/api/people" -H 'Content-Type: application/json' \
  -d "{\"given_name\":\"a\",\"family_name\":\"b$SUF\"}" -w "\nHTTP %{http_code}")
[[ "$(echo "$R" | code)" == "201" ]] || die "create 201"

echo "All API smoke checks passed."
