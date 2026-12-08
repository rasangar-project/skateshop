# Rasangar 'SKATE' Project

Aplikasi web e-commerce dan manajemen inventaris toko skateboard yang dibangun menggunakan **Go (Golang)** dan **PostgreSQL**. Sistem ini menerapkan **Clean Architecture**, autentikasi berbasis **JWT**, kontrol akses berbasis peran (**RBAC**), manajemen multi-promo, serta fitur unggah foto produk dengan kompresi otomatis ke format **WebP**.

---

## Fitur Utama

* **Autentikasi & Otorisasi (RBAC):** Registrasi dan login berbasis JWT dengan pembagian hak akses untuk *Customer*, *Admin*, dan *Manager*.
* **Manajemen Katalog Produk:** CRUD data produk lengkap dengan fitur unggah gambar yang otomatis dikonversi dan dikompresi ke format `.webp`.
* **Sistem Multi-Promo:** Pengelolaan kode/program promo aktif maupun nonaktif yang terintegrasi dengan perhitungan keranjang belanja.
* **Keranjang & Checkout:** Penambahan item, pembaruan kuantitas, penghapusan item, hingga proses *checkout* pesanan oleh pelanggan.
* **Dashboard & Rekap Manajerial:** Pencatatan penjualan manual maupun otomatis, rekapan laporan penjualan, serta pengelolaan akun karyawan (*Admin*) dan pelanggan (*Customer*).

---

## Teknologi yang Digunakan

* **Bahasa Pemrograman:** Go (Golang)
* **Web Framework:** Echo v4
* **ORM & Database:** GORM & PostgreSQL
* **Keamanan & Konfigurasi:** JWT (`golang-jwt`), Bcrypt, `godotenv`
* **Penyimpanan Media:** Local Static File Serving (`/uploads/products`)

---

## Struktur Proyek

```text
rasangar-skate-project/
├── internal/
│   ├── config/
│   │   └── db.go               # Inisialisasi koneksi & pool PostgreSQL
│   ├── domain/                 # Struct model & entitas database
│   ├── handler/                # HTTP controller (Echo handlers)
│   ├── middleware/             # Middleware JWT & validasi role (RBAC)
│   ├── repository/             # Layer akses & query database (GORM)
│   ├── usecase/                # Layer logika bisnis aplikasi
│   └── utils/                  # Helper (hashing password, formatter response)
├── uploads/
│   └── products/               # Direktori penyimpanan file foto produk (.webp)
├── main.go                     # Entry point server & definisi routing API
├── rasangar-skate-db.sql       # Skema tabel database & data awal (seed)
├── .env.example                # Template variabel environment
├── .gitignore
└── go.mod