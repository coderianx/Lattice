# Lattice

Go ile geliştirilen, ilk aşamada kimlik doğrulama altyapısını sunan; zamanla geliştirilerek **ölçeklenebilir, devasa bir sosyal medya sistemi** olmayı hedefleyen backend projesi.

> **Vizyon:** Tek bir auth servisinden başlayıp — kullanıcı profilleri, sosyal graf, içerik akışı (feed), bildirimler, gerçek zamanlı mesajlaşma — yatay ölçeklenebilir bir sosyal platforma dönüşmek. Kimlik doğrulama, bu yolculuğun ilk ve en kritik taşı.

## Teknoloji Yığını

| Bileşen | Seçim |
|---------|-------|
| Dil | Go 1.27 |
| Router | [chi v5](https://github.com/go-chi/chi) |
| Veritabanı | PostgreSQL + [pgx v5](https://github.com/jackc/pgx) |
| Kimlik doğrulama | [golang-jwt v5](https://github.com/golang-jwt/jwt) (access token), bcrypt (şifre hash) |
| Testler | testify + standart kütüphane — birim, integration, fuzz |

## Mimari

```
Lattice/
├── backend/
│   ├── main.go              # başlangıç: .env yükleme, DB bağlantısı, HTTP sunucusu
│   └── internal/
│       ├── handlers/        # HTTP katmanı — auth handler'ları ve router
│       ├── models/          # istek tipleri ve JWT claim'leri (tel formatı test'li)
│       ├── repository/       # veritabanı erişim katmanı — SQL burada yaşar
│       └── store/           # bağlantı havuzu, şema yönetimi, SQLSTATE yardımcıları
├── LICENSE
└── go.mod
```

## API

Uçlar `:8080` üzerinde `/api/v1/auth/*` altında yayınlanıyor; hepsi integration testleriyle kapsanıyor:

| Yöntem | Yol | İstek | Yanıt |
|--------|-----|-------|-------|
| POST | `/api/v1/auth/register` | `{name, username, password}` | `201 user_registered` · `400` doğrulama · `409 username_already_taken` |
| POST | `/api/v1/auth/login` | `{username, password}` | `200 {token, refresh_token}` · `401 invalid_credentials` |
| POST | `/api/v1/auth/refresh` | `{refresh_token}` | `200 yeni {token, refresh_token}` · `401 invalid_refresh_token` |

## Güvenlik Tasarımı

- Şifreler **bcrypt (cost 12)** ile hash'lenir; düz metin asla saklanmaz, 72 bayt üstü girdi reddedilir (bcrypt'in sessiz kesme sınırı aşılamaz).
- Access token: **HS256 imzalı JWT**, 30 dakika ömür, `user_id` + `username` claim'leri taşır.
- Refresh token: 32 bayt `crypto/rand`; veritabanında **yalnızca SHA-256 hash'i** saklanır — olası bir DB sızıntısında token'lar kullanılamaz.
- Refresh token'lar **tek kullanımlık**: her yenilemede yenisi verilir, eski satır `DELETE ... RETURNING` ile atomik olarak tüketilir — replay saldırısı ve çift rotasyon imkânsız.
- Süresi geçmiş refresh token istemciye sunulduğu anda veritabanından temizlenir.
- Login hataları tek tip `401 invalid_credentials` döner — kullanıcı adı tahminine (enumeration) kapalıdır.

## Hızlı Başlangıç

Gereksinim: Go 1.27+, çalışan bir PostgreSQL.

```bash
cp backend/.env.example backend/.env
# .env içindeki DB_URL ve JWT_SECRET değerlerini doldur
# güçlü bir secret için: openssl rand -base64 32

cd backend
go run .
```

Sunucu varsayılan olarak `:8080` portunda dinler ve `SIGINT`/`SIGTERM` sinyalleriyle düzgün kapanır. Tablolar ilk açılışta otomatik oluşturulur (`store.CreateTables`).

## Testler

```bash
go test -race ./...                 # birim testler — DB gerekmez
go test -tags=integration ./...     # uçtan uca akışlar — DB_URL + çalışan Postgres gerekir
```

Kapsam: doğrulama fonksiyonları (sınır değerleriyle), token üretimi ve parse-back doğrulaması, hash yardımcıları, JSON tel formatı kontratları, register → login → refresh akışı, rotasyon/tepkilit-tüm durumlar ve üç fuzz hedefi.

## Lisans

[MIT](LICENSE)
