$ErrorActionPreference = "Stop"
$workdir = Get-Location

Write-Host "[*] Installing dependencies"
npm install

Write-Host "[*] Generating CycloneDX SBOM"
npx @cyclonedx/cyclonedx-npm --output-file sbom.json

Write-Host "[*] Running Trivy filesystem scan in Docker"
docker run --rm `
  -v "${workdir}:/src" `
  aquasec/trivy:latest fs --format table /src

Write-Host "[*] Building demo image"
docker build -t gorev-09-sbom .

Write-Host "[*] Exporting image tarball"
docker save -o gorev-09-sbom.tar gorev-09-sbom

Write-Host "[*] Running Trivy image scan in Docker"
docker run --rm `
  -v "${workdir}:/src" `
  aquasec/trivy:latest image --input /src/gorev-09-sbom.tar
