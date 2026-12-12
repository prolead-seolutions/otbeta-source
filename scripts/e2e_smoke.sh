#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${CDI_API_URL:-http://localhost:8080/api/v1}"

echo "1. Checking /health..."
curl -sf "${BASE_URL}/health" | grep -q '"status":"ok"'

echo "2. Importing sample HL7 FHIR R4 Bundle..."
AUDIT_JSON=$(curl -sf -X POST "${BASE_URL}/fhir/import" \
  -H "Content-Type: application/json" \
  -d '{"resourceType":"Bundle","entry":[{"resource":{"resourceType":"Patient","id":"pat-e2e","gender":"female","birthDate":"1955-01-01","identifier":[{"value":"MRN-E2E-1"}]}},{"resource":{"resourceType":"Encounter","id":"ENC-E2E-1","class":{"code":"IMP","display":"inpatient"},"period":{"start":"2026-11-20"}}},{"resource":{"resourceType":"Condition","code":{"text":"Heart failure"}}},{"resource":{"resourceType":"Observation","code":{"text":"BNP"},"valueQuantity":{"value":1800,"unit":"pg/mL"}}}]}')

AUDIT_ID=$(echo "$AUDIT_JSON" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
echo "   Created Audit ID: ${AUDIT_ID}"

echo "3. Running CDI Rules Pipeline..."
curl -sf -X POST "${BASE_URL}/audits/${AUDIT_ID}/evaluate" > /dev/null

echo "4. Exporting PDF and DOCX reports..."
curl -sf "${BASE_URL}/audits/${AUDIT_ID}/report/export?format=pdf" -o /tmp/cdi-e2e.pdf
curl -sf "${BASE_URL}/audits/${AUDIT_ID}/report/export?format=docx" -o /tmp/cdi-e2e.docx

echo "5. Checking /metrics..."
curl -sf "${BASE_URL}/metrics" | grep -q "cdi_http_requests_total"

echo "E2E smoke check passed!"
