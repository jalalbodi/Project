# G5 — JWT Security Audit

## Amaç

JWT tabanlı kimlik doğrulama akışını denetlemek ve aşağıdaki güvenlik gereksinimlerini kod içinde zorunlu hale getirmek:

- güçlü secret
- kısa süreli token
- HttpOnly cookie depolama
- `alg=none` reddi

## Kurulum

```bash
cp .env.example .env
npm install
npm start
```

## Denetim Bulguları

### 1. Strong Secret

Uygulama, `JWT_SECRET` değeri 32 karakterden kısa ise açılmaz. Bu, zayıf HMAC secret kullanımını erkenden engeller.

### 2. Expiration

Token üretiminde `expiresIn: "15m"` kullanılmıştır. Kısa ömürlü token çalınsa bile etki penceresi daralır.

### 3. Secure Storage

Token JavaScript erişimine kapalı `HttpOnly` cookie içinde saklanır. Böylece XSS varlığında bile `document.cookie` ile erişim zorlaşır.

### 4. Reject `alg=none`

Kimlik doğrulama middleware'i önce header'ı çözüp `alg=none` kullanımını özel olarak reddeder, ardından yalnızca `HS256` ile doğrulama yapar.

## Test Adımları

```bash
curl -i -X POST http://localhost:3005/login \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"alice\"}"
```

Ardından cookie ile:

```bash
curl -i http://localhost:3005/profile \
  --cookie "access_token=<TOKEN>"
```

## OWASP İlişkisi

- A02:2021 Cryptographic Failures
- A07:2021 Identification and Authentication Failures

## Ekran Görüntüsü Yer Tutucuları

- Placeholder 1: Login sonrası `Set-Cookie` içinde `HttpOnly`
- Placeholder 2: `/profile` başarılı yanıtı
- Placeholder 3: `alg=none` token reddi
