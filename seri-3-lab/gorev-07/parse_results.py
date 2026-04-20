import json
import sys
import xml.etree.ElementTree as ET


OWASP_MAP = {
    "Missing X-Frame-Options Header": "A05:2021 Security Misconfiguration",
    "Missing Anti-clickjacking Header": "A05:2021 Security Misconfiguration",
    "X-Content-Type-Options Header Missing": "A05:2021 Security Misconfiguration",
    "Content Security Policy (CSP) Header Not Set": "A05:2021 Security Misconfiguration",
    "Strict-Transport-Security Header Not Set": "A02:2021 Cryptographic Failures",
    "Permissions Policy Header Not Set": "A05:2021 Security Misconfiguration",
    "Cross-Origin-Embedder-Policy Header Missing or Invalid": "A05:2021 Security Misconfiguration",
    "Cross-Origin-Opener-Policy Header Missing or Invalid": "A05:2021 Security Misconfiguration",
    "Cross-Origin-Resource-Policy Header Missing or Invalid": "A05:2021 Security Misconfiguration",
    "SQL Injection": "A03:2021 Injection",
    "Cross Site Scripting": "A03:2021 Injection",
}


def parse_nmap(path):
    root = ET.parse(path).getroot()
    findings = []
    for host in root.findall("host"):
      for port in host.findall("./ports/port"):
        state = port.find("state")
        service = port.find("service")
        if state is not None and state.attrib.get("state") == "open":
            findings.append(
                {
                    "type": "network",
                    "port": port.attrib.get("portid"),
                    "service": service.attrib.get("name") if service is not None else "unknown",
                    "product": service.attrib.get("product", "") if service is not None else "",
                }
            )
    return findings


def parse_zap(path):
    with open(path, "r", encoding="utf-8") as file:
        payload = json.load(file)

    findings = []
    for site in payload.get("site", []):
        for alert in site.get("alerts", []):
            findings.append(
                {
                    "type": "web",
                    "name": alert.get("name"),
                    "risk": alert.get("riskdesc"),
                    "owasp": OWASP_MAP.get(alert.get("name"), "Manual review required"),
                    "evidence": alert.get("instances", []),
                }
            )
    return findings


def main():
    if len(sys.argv) != 3:
        raise SystemExit("Usage: python parse_results.py <nmap.xml> <zap.json>")

    nmap_findings = parse_nmap(sys.argv[1])
    zap_findings = parse_zap(sys.argv[2])

    print(json.dumps({"nmap": nmap_findings, "zap": zap_findings}, indent=2))


if __name__ == "__main__":
    main()
