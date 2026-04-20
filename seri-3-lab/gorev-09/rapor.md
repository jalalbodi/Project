# G9 — SBOM + CVE Scan

## Amaç

CycloneDX formatında SBOM üretmek ve Trivy ile hem dosya sistemi hem container image düzeyinde CVE taraması yapmak.

## Zafiyetli Bağımlılıklar

`package.json` içinde kasıtlı olarak eski sürümler kullanılmıştır:

- `lodash 4.17.19`
- `express 4.17.1`

Önerilen yamalı sürümler `package-fixed.json` içinde verilmiştir.

PowerShell akışı image tarball dışa aktarımı kullanır; böylece Trivy image taraması, host Docker socket'ine erişmeden de Windows üzerinde çalışır.

## Komutlar

```bash
chmod +x commands.sh
./commands.sh
```

Windows / PowerShell:

```powershell
.\commands.ps1
```

## Beklenen Bulgular

- `lodash < 4.17.21` için bilinen prototype pollution / command injection riskleri
- eski `express` zincirinde transitif paket riskleri

## Savunma

- SBOM üretimini CI pipeline içine al
- Trivy taramasını merge kapısı haline getir
- kritik CVE içeren build'leri blokla
- bağımlılık sabitleme ve düzenli güncelleme politikası uygula

## OWASP İlişkisi

- A06:2021 Vulnerable and Outdated Components
- A08:2021 Software and Data Integrity Failures

## Ekran Görüntüsü Yer Tutucuları

- Placeholder 1: Üretilen `sbom.json`
- Placeholder 2: Trivy bulguları tablosu
- Placeholder 3: Güncellenmiş bağımlılıklarla temizlenmiş tarama
