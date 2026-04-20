#!/usr/bin/env bash
set -euo pipefail

TARGET="${1:-https://example.com}"

echo "[*] Running Nmap service discovery"
nmap -sV -Pn -T4 -oX sample-nmap.xml "${TARGET#https://}"

echo "[*] Running OWASP ZAP baseline scan"
docker run --rm -t \
  -v "$(pwd):/zap/wrk" \
  ghcr.io/zaproxy/zaproxy:stable \
  zap-baseline.py -t "$TARGET" -J sample-zap.json -r zap-report.html

echo "[*] Parsing outputs"
python parse_results.py sample-nmap.xml sample-zap.json
