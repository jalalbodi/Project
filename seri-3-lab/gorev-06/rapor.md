# G6 — OAuth2 + PKCE

## Amaç

Google OAuth2 giriş akışını PKCE ile uygulamak ve aşağıdaki adımları görünür hale getirmek:

- `code_verifier` üretimi
- `code_challenge` hesaplanması
- kullanıcı yönlendirmesi
- callback doğrulaması
- token exchange

## Kurulum

```bash
cp .env.example .env
npm install
npm start
```

Google Cloud Console tarafında:

- OAuth consent screen yapılandır
- Web application client oluştur
- redirect URI olarak `http://localhost:3006/auth/google/callback` ekle

## Tam Yerel Test Seçeneği

Gerçek Google hesabı ve OAuth istemci bilgileri olmadan akışı uçtan uca doğrulamak için bu proje ayrıca yerel bir mock OAuth provider içerir.

Örnek yerel test ayarları:

```env
GOOGLE_CLIENT_ID=mock-client
GOOGLE_CLIENT_SECRET=mock-secret
GOOGLE_REDIRECT_URI=http://localhost:3006/auth/google/callback
OAUTH_AUTHORIZE_URL=http://localhost:9090/o/oauth2/v2/auth
OAUTH_TOKEN_URL=http://localhost:9090/token
COOKIE_SECURE=false
```

Ardından:

```bash
npm run mock-provider
npm start
```

Bu mod, gerçek Google OAuth uç noktalarının yerine PKCE doğrulaması yapan yerel bir test sağlayıcısı kullanır. Üretim akışı yine Google endpoint'leri ile çalışır.

## Akış

1. `/auth/google` isteği yeni `state` ve `code_verifier` üretir.
2. `code_challenge = BASE64URL(SHA256(code_verifier))` hesaplanır.
3. Kullanıcı Google authorize endpoint'ine yönlendirilir.
4. Callback sırasında `state` doğrulanır.
5. Sunucu `code_verifier` ile token endpoint'ine istek atar.

## Güvenlik Notları

- PKCE, authorization code interception riskini azaltır.
- `state` CSRF benzeri yönlendirme sahteciliğini önler.
- `code_verifier` kısa ömürlü HttpOnly cookie içinde tutulur.
- Üretimde `secure: true` ve HTTPS zorunlu olmalıdır.

## OWASP İlişkisi

- A07:2021 Identification and Authentication Failures
- A02:2021 Cryptographic Failures

## Ekran Görüntüsü Yer Tutucuları

- Placeholder 1: Google authorize yönlendirmesi
- Placeholder 2: Başarılı callback yanıtı
- Placeholder 3: Hatalı state durumunda 400 yanıtı
