# G3 — XSS + CSP

## Amaç

Reflected XSS zafiyetini göstermek ve iki savunmayı birlikte uygulamak:

- çıktı kodlama
- Content Security Policy

## Kurulum

```bash
npm install
npm start
```

## Saldırı

Zafiyetli endpoint:

```text
http://localhost:3003/vuln?message=<script>alert('xss')</script>
```

Beklenen sonuç:

- tarayıcı JavaScript'i çalıştırır
- kullanıcı girdisi HTML içine ham biçimde basıldığı için reflected XSS oluşur

## Savunma

Güvenli endpoint:

```text
http://localhost:3003/secure?message=<script>alert('xss')</script>
```

Beklenen sonuç:

- payload ekranda metin olarak görünür
- CSP nedeniyle inline script yürütülmez

## Teknik Not

Tek başına CSP yeterli değildir; bazı durumlarda eski tarayıcılar, zayıf politika tanımları veya farklı sink noktaları savunmayı aşılabilir hale getirebilir. Bu nedenle:

- önce çıktı kodlama
- ardından CSP

birlikte kullanılmalıdır.

## OWASP İlişkisi

- A03:2021 Injection
- A05:2021 Security Misconfiguration

## Ekran Görüntüsü Yer Tutucuları

- Placeholder 1: `/vuln` üzerinde çalışan `alert`
- Placeholder 2: `/secure` üzerinde düz metne dönmüş payload
- Placeholder 3: Response header içinde CSP
