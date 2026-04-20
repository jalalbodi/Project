# G4 — CSRF Protection

## Amaç

CSRF koruması olmayan para transferi işlevinin nasıl sömürülebildiğini göstermek ve aynı işlevi `csurf` ile güvenli hale getirmek.

## Kurulum

```bash
npm install
npm start
```

## Saldırı Gösterimi

1. Kurban kullanıcı tarayıcıda `http://localhost:3004/unsafe/transfer` sayfasını açar.
2. Saldırgan `attack.html` dosyasını kurbana açtırır.
3. Sayfa otomatik POST isteği gönderir.

Sonuç:

- istek kullanıcının oturumu ile birlikte gider
- sunucu istek kaynağını doğrulamadığı için transfer gerçekleşir

## Savunma Gösterimi

Güvenli akış:

- `GET /transfer` formu sunucu tarafında CSRF token ile üretir
- `POST /transfer` aynı token'ı doğrular

Token olmadan istek gönderildiğinde beklenen davranış:

- `403 Forbidden`

## Doğrulama Komutları

```bash
curl -i -X POST http://localhost:3004/unsafe/transfer \
  -d "to=attacker&amount=9999"
```

```bash
curl -i -X POST http://localhost:3004/transfer \
  -d "to=attacker&amount=9999"
```

İkinci istek token taşımadığı için reddedilmelidir.

## OWASP İlişkisi

- A01:2021 Broken Access Control
- A07:2021 Identification and Authentication Failures

## Ekran Görüntüsü Yer Tutucuları

- Placeholder 1: `attack.html` ile tetiklenen sahte transfer
- Placeholder 2: Token'sız `/transfer` isteğinde 403
