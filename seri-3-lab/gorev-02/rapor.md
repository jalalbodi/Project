# G2 — SQL Injection

## Amaç

Kasıtlı olarak zafiyetli bir giriş akışı oluşturup SQL Injection saldırısını göstermek ve aynı işlevin parametreli sorgu ile nasıl güvenli hale getirileceğini kanıtlamak.

## Kurulum

```bash
npm install
npm run seed
```

This seed step is self-contained and does not require the external `sqlite3` CLI.

## Saldırı Senaryosu

### Zafiyetli sürümü çalıştır

```bash
npm run vuln
```

### Saldırı isteği

```bash
curl -X POST http://localhost:3001/login \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"admin' OR 1=1 --\",\"password\":\"irrelevant\"}"
```

Beklenen sonuç:

- saldırgan geçerli parola bilmeden giriş yapar
- dönen yanıt içinde oluşturulan SQL sorgusu görünür

## Savunma

### Güvenli sürümü çalıştır

```bash
npm run secure
```

### Aynı payload ile tekrar dene

```bash
curl -X POST http://localhost:3002/login \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"admin' OR 1=1 --\",\"password\":\"irrelevant\"}"
```

Beklenen sonuç:

- uygulama `401 Invalid credentials` döndürür
- parametreli sorgu nedeniyle payload veri olarak ele alınır

## Teknik Açıklama

Zafiyetli kod:

- kullanıcı girdisini string birleştirerek SQL içine ekler
- yorum operatörü `--` ile parolanın geri kalan kısmı etkisiz hale gelir

Savunma:

- `?` placeholder ile parametreli sorgu
- sürücü, değeri SQL komutu yerine literal veri olarak işler

## OWASP İlişkisi

- A03:2021 Injection

## Ekran Görüntüsü Yer Tutucuları

- Placeholder 1: Başarılı SQLi ile giriş
- Placeholder 2: Güvenli sürümde 401 yanıtı
