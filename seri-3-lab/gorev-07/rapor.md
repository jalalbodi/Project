# G7 — Nmap + ZAP

## Amaç

Altyapı ve uygulama düzeyi görünürlüğü birleştirmek:

- `nmap` ile açık port ve servis tespiti
- `OWASP ZAP` ile web uygulama bulguları
- bulguları OWASP kategorilerine eşlemek

## Komutlar

```bash
chmod +x commands.sh
./commands.sh https://example.com
```

Windows / PowerShell:

```powershell
.\commands.ps1 -Target https://example.com
```

## Üretilen Artefaktlar

- `sample-nmap.xml`
- `sample-zap.json`
- `zap-report.html`

## Bulguların Yorumu

Örnek bulgular:

- `Missing X-Frame-Options Header` → A05:2021 Security Misconfiguration
- `X-Content-Type-Options Header Missing` → A05:2021 Security Misconfiguration
- Nmap ile görülen `nginx/1.18.0` sürümü → ek CVE araştırması gerektirir

## Savunma Önerileri

- açık gereksiz portları kapat
- reverse proxy katmanında güvenlik header'larını zorunlu kıl
- Nmap sürüm tespiti sonrası servis hardening uygula
- ZAP bulgularını CI/CD içinde tekrar eden taramalara taşı

## Ekran Görüntüsü Yer Tutucuları

- Placeholder 1: Nmap terminal çıktısı
- Placeholder 2: ZAP HTML raporu
- Placeholder 3: Python parser JSON çıktısı
