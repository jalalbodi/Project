# G8 — SAST Pipeline

## Amaç

GitHub Actions üzerinde çalışan bir SAST pipeline kurmak, Semgrep ile güvenlik bulgusu üretmek ve zafiyetli kodu güvenli sürümle düzeltmek.

## CI İş Akışı

Dosya:

- `.github/workflows/semgrep.yml`

Özellikler:

- Pull Request açıldığında tetiklenir
- `p/owasp-top-ten` kural seti ile tarama yapar
- SARIF çıktısını GitHub Security sekmesine yükler

## Zafiyetli Kod

`app/vulnerable.py` içinde:

- `subprocess.check_output(..., shell=True)` kullanıldığı için command injection riski vardır

Örnek tehlikeli girdi:

```bash
TARGET="127.0.0.1; whoami" python app/vulnerable.py
```

## Düzeltme

`app/secure.py` içinde:

- `shell=False`
- argümanlar liste olarak iletilir

## Yerel Test

```bash
python app/vulnerable.py
python app/secure.py
semgrep --config p/owasp-top-ten app/
```

Windows / Docker-based Semgrep:

```powershell
.\commands.ps1
```

## OWASP İlişkisi

- A03:2021 Injection
- A08:2021 Software and Data Integrity Failures

## Ekran Görüntüsü Yer Tutucuları

- Placeholder 1: GitHub Actions başarılı Semgrep koşusu
- Placeholder 2: Semgrep bulgusu
- Placeholder 3: Güvenli dosya ile temiz sonuç
