# G1 — OWASP Mapping

## İncelenen Proje

- Proje: [OWASP Juice Shop](https://github.com/juice-shop/juice-shop)
- Tür: Eğitim amaçlı kasıtlı olarak zafiyet içeren açık kaynak web uygulaması
- Amaç: OWASP Top 10 risklerini gerçek bir kod tabanı ve uygulama davranışı üzerinden haritalamak

## Çalıştırma Komutları

```bash
git clone https://github.com/juice-shop/juice-shop.git
cd juice-shop
docker compose up
```

## OWASP Top 10 Eşlemesi

| Risk | Juice Shop örneği | Mevcut koruma | Boşluk / eksik |
| --- | --- | --- | --- |
| A01:2021 Broken Access Control | Yönetici işlevlerine istemci tarafı yönlendirme ile ulaşma denemeleri | Bazı rotalarda rol kontrolü ve JWT doğrulaması bulunur | Eğitim senaryolarında istemci tarafı kontrolün tek başına yeterli olmadığını gösteren boşluklar kasıtlı olarak bırakılmıştır |
| A02:2021 Cryptographic Failures | Zayıf parola politikaları ve hassas verilerin kötü korunması | Parolalar hashlenir, TLS ile çalıştırılabilir | Güvenli anahtar yönetimi ve veri minimizasyonu senaryoları eksik bırakılmıştır |
| A03:2021 Injection | SQL Injection ve NoSQL Injection challenge'ları | Bazı sorgularda ORM koruması vardır | Girdi doğrulama ve parametreli sorgular kasıtlı olarak her yerde uygulanmaz |
| A05:2021 Security Misconfiguration | Hata çıktılarının fazla bilgi sızdırması, debug davranışları | Standart framework ayarları ve bazı header'lar | Kasıtlı olarak zayıf CSP ve yapılandırma açıkları bırakılır |
| A07:2021 Identification and Authentication Failures | Brute-force ve oturum yönetimi challenge'ları | JWT tabanlı kimlik doğrulama | MFA, oturum bağlama ve gelişmiş oturum sertleştirmesi eksiktir |

## Koruma Analizi

### 1. Broken Access Control

Juice Shop bazı rotalarda role dayalı yetkilendirme uygular. Buna rağmen eğitim amacıyla istemci tarafı kontrollerin atlatılabileceği senaryolar bulunur. Bu, sunucu tarafı zorunlu erişim denetiminin neden kritik olduğunu gösterir.

### 2. Cryptographic Failures

Parola hashleme mevcut olsa da uygulama hassas veri sınıflandırması ve anahtar yönetimi açısından gerçek üretim uygulaması sertliğinde değildir. Gerçek sistemlerde:

- gizli değerler HSM/KMS üzerinde yönetilmeli
- veri tabanında minimum veri tutulmalı
- TLS zorunlu hale getirilmeli

### 3. Injection

Uygulama, injection zafiyetlerini kasıtlı olarak görünür kılar. Bu laboratuvar için önemli ders:

- her sorgu parametreli olmalı
- ORM kullanılsa bile string birleştirme yasaklanmalı
- pozitif liste doğrulama eklenmeli

### 4. Security Misconfiguration

Varsayılan hata sayfaları ve gevşek header ayarları saldırganın teknoloji yığını hakkında bilgi toplamasını kolaylaştırabilir. Üretim ortamında:

- debug kapatılmalı
- hata mesajları standartlaştırılmalı
- CSP, HSTS, X-Content-Type-Options, Referrer-Policy zorunlu olmalı

### 5. Authentication Failures

JWT kullanımı tek başına yeterli değildir. Üretim önerileri:

- kısa ömürlü erişim token'ı
- HttpOnly cookie depolama
- brute-force limitleme
- MFA

## Sonuç

Juice Shop, OWASP Top 10 risklerini tek bir uygulamada göstermek için uygun bir açık kaynak örnektir. Güçlü yanı eğitim değeri, zayıf yanı ise üretim sistemi gibi kullanılmaması gerektiğidir.

## Ekran Görüntüsü Yer Tutucuları

- Placeholder 1: Juice Shop ana ekranı
- Placeholder 2: Challenge panelinde injection kategorisi
- Placeholder 3: Yetkisiz erişim denemesi örneği
