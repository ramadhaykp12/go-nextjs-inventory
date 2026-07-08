# Inventory Management System

Sebuah sistem manajemen inventaris *full-stack* yang dibangun dengan pendekatan *Clean Architecture*. Aplikasi ini dirancang untuk mengelola stok barang dengan efisiensi tinggi, keamanan data yang terjamin, dan kemudahan dalam pemeliharaan (maintainability).

## 🚀 Fitur Utama
* **CRUD Barang**: Operasi lengkap untuk mengelola data inventaris (Create, Read, Update, Delete).
* **Validasi Data**: Validasi ketat pada sisi backend untuk memastikan integritas data (harga > 0, stok >= 0, dll).
* **Arsitektur Modular**: Implementasi *Clean Architecture* untuk memisahkan logika bisnis, database, dan API layer.
* **Teruji**: Dilengkapi dengan *Unit* dan *Integration Testing* untuk menjamin stabilitas aplikasi.

## 🛠 Tech Stack
* **Backend**: Go (Golang) dengan framework [Gin-Gonic](https://github.com/gin-gonic/gin) & [GORM](https://gorm.io/).
* **Frontend**: Next.js (App Router) dengan Tailwind CSS.
* **Database**: PostgreSQL.
* **Testing**: Go `testing` package & `httptest`.

## ⚙️ Development Life Cycle (SDLC)
Proyek ini dikembangkan menggunakan siklus pengembangan perangkat lunak yang terstruktur:
1.  **Planning & Analysis**: Definisi kebutuhan sistem untuk manajemen stok barang digital.
2.  **Design**: Penerapan *Separation of Concerns* melalui struktur folder yang modular.
3.  **Implementation**: Penulisan kode dengan standar *idiomatic Go* dan *Best Practices* REST API.
4.  **Testing**: Melakukan pengujian otomatis (Unit & Integration) untuk setiap modul CRUD guna meminimalisir bug.
5.  **Deployment Readiness**: Konfigurasi siap untuk containerization (Docker) dan manajemen environment yang aman.

## 📁 Struktur Proyek
```text
/inventory-management-system
├── /backend
│   ├── /config      # Konfigurasi database
│   ├── /controllers # Logika endpoint API
│   ├── /models      # Data struct dan validasi
│   ├── /routes      # Definisi routing
│   └── main.go      # Entry point aplikasi
├── /frontend        # Next.js application
├── /docs            # Dokumentasi API & Postman Collection
└── README.md