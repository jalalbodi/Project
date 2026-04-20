#!/usr/bin/env bash
set -euo pipefail

echo "[*] Installing dependencies"
npm install

echo "[*] Generating CycloneDX SBOM"
npx @cyclonedx/cyclonedx-npm --output-file sbom.json

echo "[*] Running Trivy filesystem scan"
trivy fs --format table .

echo "[*] Building demo image"
docker build -t gorev-09-sbom .

echo "[*] Running Trivy image scan"
trivy image gorev-09-sbom
