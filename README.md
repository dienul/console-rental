# Game Console Rental API

Mini Project Hacktiv8 Phase 2. Customer dapat menyewa console dengan saldo akun, sementara admin memverifikasi pengajuan top up dan mengonfirmasi pengembalian. API menggunakan Go, Gin, PostgreSQL, GORM, JWT, bcrypt, dan RAWG.

## Menjalankan secara lokal

Siapkan Go sesuai versi pada `go.mod` dan PostgreSQL lokal. Buat database aplikasi, salin `.env.example` ke `.env`, lalu isi konfigurasi database, JWT, RAWG, dan akun admin. Pada startup, aplikasi memeriksa koneksi PostgreSQL, menjalankan migrasi GORM, dan membuat akun admin jika belum ada.

```bash
go run ./cmd/api
```

- Health check di [http://localhost:8080/health](http://localhost:8080/health).
- Swagger UI di [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html).
- Swagger JSON di [http://localhost:8080/swagger/doc.json](http://localhost:8080/swagger/doc.json).
- Jika nilai `PORT` berbeda, sesuaikan port pada URL.

Autentikasi dengan `POST /api/v1/auth/login`, lalu masukkan `Bearer <token>` pada tombol **Authorize** di Swagger UI. Skema request dan response, contoh nilai, parameter, dan status HTTP tersedia per endpoint. Isi password akun sendiri untuk request register atau login.

### Contoh request dan response

`POST /api/v1/topups` dengan JWT customer dan `Content-Type: application/json`:

```json
{
  "amount": 10000,
  "sender_name": "Sample Customer",
  "bank_name": "SAMPLE BANK",
  "transfer_reference": "DEMO-TRANSFER-01"
}
```

`GET /api/v1/topups?page=1&limit=10&status=pending` untuk akun tanpa pengajuan yang cocok mengembalikan HTTP 200:

```json
{
  "success": true,
  "message": "Top up history retrieved successfully",
  "data": [],
  "error": null,
  "meta": { "page": 1, "limit": 10, "total_items": 0, "total_pages": 0 }
}
```

## Generate Swagger

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.6
swag init -d cmd/api,internal/handler,internal/router,internal/dto,internal/response -g main.go -o docs
go build ./...
```

## Menjalankan tes

```bash
go test ./... -count=1 -cover
```

Unit dan HTTP test menggunakan fixture lokal. Suite integrasi melakukan skip ketika `TEST_DATABASE_URL` belum disetel. Siapkan database **khusus tes** dengan nama berakhiran `_test` dan user yang bisa membuat schema pada database tersebut. Suite membuat schema acak per skenario dan membersihkan schema tersebut setelah pengujian. Set `TEST_DATABASE_URL` dari konfigurasi lokal tanpa menyimpan kredensial di repo, kemudian jalankan:

```bash
go test ./internal/repository -run TestPostgresTransactions -count=1 -v
```

