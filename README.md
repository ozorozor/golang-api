# API Go Example

REST API sederhana menggunakan Go, Gin, GORM, MySQL, bcrypt, dan JWT.

## Base URL

```text
http://localhost:8080/api/v1
```

## Persyaratan

- Go 1.27.5 atau versi yang kompatibel
- MySQL
- Database bernama `belajar_go`
- User MySQL dapat login dengan:
  - Host: `127.0.0.1`
  - Port: `3306`
  - Username: `root`
  - Password: kosong

Konfigurasi database saat ini berada di `config/database.go`.

## Menjalankan API

1. Buat database MySQL:

```sql
CREATE DATABASE belajar_go;
```

2. Jalankan aplikasi:

```bash
go run main.go
```

Server berjalan pada port `8080`.

## Format Umum

### Respons sukses

```json
{
  "status": "success",
  "data": {}
}
```

### Respons error

```json
{
  "error": "pesan error"
}
```

## Autentikasi

Endpoint register dan login menggunakan MySQL. Login menghasilkan JWT yang berlaku selama 24 jam.

Untuk request yang memerlukan autentikasi, kirim token pada header:

```text
Authorization: Bearer <token>
```

Saat ini endpoint task belum dipasang middleware autentikasi.

---

# Endpoint

## Register

Membuat akun baru.

```http
POST /api/v1/register
Content-Type: application/json
```

### Body

| Field | Tipe | Wajib | Aturan |
|---|---|---:|---|
| `username` | string | Ya | Harus unik |
| `email` | string | Ya | Format email valid dan harus unik |
| `password` | string | Ya | Minimal 6 karakter |

```json
{
  "username": "budi",
  "email": "budi@example.com",
  "password": "rahasia123"
}
```

### Contoh cURL

```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"budi\",\"email\":\"budi@example.com\",\"password\":\"rahasia123\"}"
```

### Respons `201 Created`

```json
{
  "status": "register berhasil",
  "data": {
    "id": 1,
    "username": "budi",
    "email": "budi@example.com",
    "password": "<bcrypt password hash>"
  }
}
```

### Respons `400 Bad Request`

Terjadi jika body tidak valid atau pendaftaran gagal.

```json
{
  "error": "Key: 'User.Email' Error:Field validation for 'Email' failed on the 'email' tag"
}
```

---

## Login

Memvalidasi email dan password, lalu menghasilkan JWT.

```http
POST /api/v1/login
Content-Type: application/json
```

### Body

| Field | Tipe | Wajib | Aturan |
|---|---|---:|---|
| `email` | string | Ya | Format email valid |
| `password` | string | Ya | - |

```json
{
  "email": "budi@example.com",
  "password": "rahasia123"
}
```

### Contoh cURL

```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"budi@example.com\",\"password\":\"rahasia123\"}"
```

### Respons `200 OK`

```json
{
  "status": "login berhasil",
  "token": "<jwt-token>"
}
```

### Respons `401 Unauthorized`

```json
{
  "error": "invalid credentials"
}
```

Contoh jika email tidak ditemukan:

```json
{
  "error": "user not found"
}
```

---

## Ambil Semua Task

Mengambil seluruh task yang tersimpan di memory.

```http
GET /api/v1/tasks
```

### Contoh cURL

```bash
curl http://localhost:8080/api/v1/tasks
```

### Respons `200 OK`

```json
{
  "status": "success",
  "data": [
    {
      "id": 1,
      "title": "Belajar Struktur Folder Go",
      "done": true
    }
  ]
}
```

> Task menggunakan penyimpanan in-memory. Data akan kembali ke default dan akan hilang setelah aplikasi restart.

---

## Tambah Task

Menambahkan task baru ke penyimpanan in-memory.

```http
POST /api/v1/tasks
Content-Type: application/json
```

### Body

| Field | Tipe | Wajib | Aturan |
|---|---|---:|---|
| `title` | string | Ya | Tidak boleh kosong atau hanya berisi spasi |
| `done` | boolean | Tidak | Nilai default jika tidak dikirim: `false` |
| `id` | integer | Tidak | Akan ditimpa dengan ID otomatis |

```json
{
  "title": "Mempelajari REST API",
  "done": false
}
```

### Contoh cURL

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d "{\"title\":\"Mempelajari REST API\",\"done\":false}"
```

### Respons `201 Created`

```json
{
  "status": "created",
  "data": {
    "id": 2,
    "title": "Mempelajari REST API",
    "done": false
  }
}
```

### Respons `400 Bad Request`

Jika judul hanya berupa spasi:

```json
{
  "error": "judul task tidak boleh kosong atau hanya spasi"
}
```

Jika format JSON tidak valid:

```json
{
  "error": "invalid character ..."
}
```

---

# Ringkasan Endpoint

| Method | Endpoint | Deskripsi | Autentikasi |
|---|---|---|---|
| POST | `/api/v1/register` | Membuat akun | Tidak |
| POST | `/api/v1/login` | Login dan mendapatkan JWT | Tidak |
| GET | `/api/v1/tasks` | Mengambil semua task | Tidak |
| POST | `/api/v1/tasks` | Menambah task | Tidak |
