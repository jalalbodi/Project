# G10 — Security Headers

## Amaç

Express uygulamasına `Helmet` tabanlı güvenlik başlıkları ekleyerek A/A+ seviyesinde header hijyeni elde etmek.

## Kurulum

```bash
npm install
npm start
```

## Uygulanan Header'lar

- `Content-Security-Policy`
- `Strict-Transport-Security`
- `X-Content-Type-Options`
- `X-Frame-Options`
- `Referrer-Policy`
- `Permissions-Policy`

## Doğrulama

```bash
curl -I http://localhost:3010
```

Harici doğrulama:

- `securityheaders.com`
- `Mozilla Observatory`

Not: HSTS ve bazı puan bileşenleri gerçek TLS yayını ile daha iyi ölçülür; bu yüzden yerelde A, ters proxy + HTTPS arkasında A+ beklenir.

## OWASP İlişkisi

- A05:2021 Security Misconfiguration

## Ekran Görüntüsü Yer Tutucuları

- Placeholder 1: `curl -I` başlık çıktısı
- Placeholder 2: SecurityHeaders puan ekranı
- Placeholder 3: Mozilla Observatory sonucu
