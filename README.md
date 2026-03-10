## Hospital Backend (Go) – Studi Kasus Rumah Sakit

Aplikasi backend sederhana untuk seleksi Backend Developer PT. Orde Digital Intelektual.

### Git – Inisialisasi & Push

1. Inisialisasi repo (jika belum):
   ```bash
   git init
   ```

2. Tambahkan file:
   ```bash
   git add .
   ```

3. Commit pertama:
   ```bash
   git commit -m "Initial commit: Hospital backend API"
   ```

4. Tambahkan remote (ganti URL dengan repo kamu):
   ```bash
   git remote add origin https://github.com/username/be-test-ordent.git
   ```

5. Push ke branch `main`:
   ```bash
   git branch -M main
   git push -u origin main
   ```

---
Studi kasus: **Rumah Sakit** dengan alur:
- CRUD Dokter
- CRUD Pasien
- Registrasi pasien
- Asesmen medis pasien

### Fitur Utama
- Endpoint **login** dengan JWT.
- Mekanisme **autentikasi & otorisasi** (role `admin` dan `doctor`) pada beberapa endpoint.
- Konfigurasi aplikasi menggunakan file teks `config.yaml`.
- Penyimpanan: **in-memory** (default) atau **PostgreSQL** (jika `database` di config atau env `DATABASE_URL` diset).

### Struktur Endpoint (ringkas)
- `POST /login` – login dan mendapatkan JWT.
- `GET /doctors` – list dokter.
- `POST /doctors` – tambah dokter (hanya admin).
- `PUT /doctors/:id` – update dokter (admin).
- `DELETE /doctors/:id` – hapus dokter (admin).
- `GET /patients` – list pasien.
- `POST /patients` – tambah pasien (admin).
- `PUT /patients/:id` – update pasien (admin).
- `DELETE /patients/:id` – hapus pasien (admin).
- `POST /patients/:id/register` – registrasi pasien (admin).
- `POST /patients/:id/assessments` – tambah asesmen medis (role `doctor`).
- `GET /patients/:id/assessments` – lihat asesmen medis pasien (doctor/admin).

Semua endpoint di atas (kecuali `/login`) dilindungi JWT.

### Menjalankan Aplikasi

**Tanpa database (in-memory):**
```bash
go mod tidy
go run .
```
Server berjalan di port dari `config.yaml` (default `8080`).

**Dengan Docker (PostgreSQL) – step by step:**

1. Pastikan Docker Desktop sudah berjalan (ikon hijau di system tray).
2. Buka terminal di folder project (`c:\test\be-test-ordent`).
3. Jalankan:
   ```bash
   docker compose up --build
   ```
4. Tunggu sampai build selesai dan muncul log `starting server on :8080`.
5. API siap diakses di **http://localhost:8080**.
6. Login (contoh):
   - Admin: `POST /login` → body `{"username":"admin","password":"admin123"}`
   - Doctor: `POST /login` → body `{"username":"doctor1","password":"doctor123"}`
7. Untuk stop: tekan `Ctrl+C`, lalu jalankan `docker compose down` jika ingin hapus container.

**Info koneksi PostgreSQL (jika perlu akses langsung):**
- Host: `localhost`
- Port: `5432`
- User: `postgres`
- Password: `postgres`
- Database: `hospital`
- Tabel (`doctors`, `patients`, `assessments`) dibuat otomatis saat app start.

**Lokal dengan PostgreSQL:**  
Uncomment blok `database` di `config.yaml` dan sesuaikan host/port/user/password/dbname, lalu jalankan `go run .`.

### Konfigurasi
- `config.yaml`: port server, JWT, daftar user, (opsional) koneksi database.
- Env `DATABASE_URL`: override koneksi DB (contoh: `postgres://user:pass@host:5432/dbname?sslmode=disable`). Dipakai oleh Docker.

