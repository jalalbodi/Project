param(
  [string]$Target = "https://example.com"
)

$ErrorActionPreference = "Stop"
$workdir = Get-Location
$hostTarget = ([Uri]$Target).Host

Write-Host "[*] Running Nmap in Docker"
docker run --rm instrumentisto/nmap -sV -Pn -T4 -oX - $hostTarget | Set-Content -Encoding utf8 sample-nmap.xml

Write-Host "[*] Running OWASP ZAP baseline in Docker"
docker run --rm -t `
  -v "${workdir}:/zap/wrk" `
  ghcr.io/zaproxy/zaproxy:stable `
  zap-baseline.py -t $Target -J sample-zap.json -r zap-report.html

Write-Host "[*] Parsing outputs"
python parse_results.py sample-nmap.xml sample-zap.json
