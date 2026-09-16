#!/usr/bin/env bash
# Generate a local mTLS CA and per-service certificates for compose smoke tests.
# Requires openssl. For browser-trusted MCP ingress certs use mkcert (see runbook).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${ROOT}/deploy/compose/certs/mtls"
VALID_DAYS="${AES_MTLS_CERT_DAYS:-825}"

mkdir -p "$OUT"

gen_ca() {
  openssl ecparam -genkey -name prime256v1 -noout -out "$OUT/ca-key.pem"
  openssl req -x509 -new -key "$OUT/ca-key.pem" -sha256 -days "$VALID_DAYS" \
    -subj "/CN=AES Local mTLS CA" -out "$OUT/ca.pem"
}

gen_leaf() {
  local name="$1"
  openssl ecparam -genkey -name prime256v1 -noout -out "$OUT/${name}-key.pem"
  openssl req -new -key "$OUT/${name}-key.pem" \
    -subj "/CN=aes-${name}" -out "$OUT/${name}.csr"
  openssl x509 -req -in "$OUT/${name}.csr" -CA "$OUT/ca.pem" -CAkey "$OUT/ca-key.pem" \
    -CAcreateserial -out "$OUT/${name}-cert.pem" -days "$VALID_DAYS" -sha256 \
    -extfile <(printf "subjectAltName=DNS:aes-${name},DNS:localhost,DNS:${name},IP:127.0.0.1\nextendedKeyUsage=clientAuth,serverAuth")
  rm -f "$OUT/${name}.csr"
  cp "$OUT/ca.pem" "$OUT/${name}-ca.pem"
}

gen_ca
for svc in gateway repository projection ontology validation; do
  gen_leaf "$svc"
done

cat <<EOF
Generated mTLS material in ${OUT}/
Export for compose mTLS profile:
  export AES_REPOSITORY_TLS_CERT=${OUT}/repository-cert.pem
  export AES_REPOSITORY_TLS_KEY=${OUT}/repository-key.pem
  export AES_REPOSITORY_TLS_CA=${OUT}/repository-ca.pem
  export AES_GATEWAY_TLS_CERT=${OUT}/gateway-cert.pem
  export AES_GATEWAY_TLS_KEY=${OUT}/gateway-key.pem
  export AES_GATEWAY_TLS_CA=${OUT}/gateway-ca.pem
EOF
