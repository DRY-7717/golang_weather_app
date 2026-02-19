# **Golang Weather API**

👋 Selamat datang di **Golang Weather API**, sebuah service backend untuk melakukan **ingest dan penyediaan data cuaca** menggunakan **Golang 1.25**, **Fiber**, **GORM**, dan **PostgreSQL**.

Service ini:

- Mengambil data cuaca dari external API setiap **15 menit**
- Menyimpan data sebagai **time-series** ke PostgreSQL
- Menyediakan endpoint untuk **cuaca saat ini** dan **history cuaca**
- Menggunakan struktur modular (handler, service, repository)
- Siap dijalankan secara lokal maupun menggunakan Docker

# **🛠️ Teknologi yang Digunakan**

- **Golang 1.25** - Bahasa utama backend
- **Fiber** - Web framework cepat dan ringan
- **GORM** - ORM untuk integrasi dengan PostgreSQL
- **PostgreSQL** - Database relasional
- **Golang-Migrate** - Untuk migrasi database
- **Air** - Hot reload untuk development
- **Swagger** - Dokumentasi API interaktif
- **External API** - Open-Meteo

# **✨ Features**

- Ingest data otomatis setiap 15 menit
- Append-only time-series data
- REST API current weather
- REST API weather history (pagination)
- Clean structure (handler → service → repository)

# **⚡ Setup**

Sebelum menjalankan aplikasi, kita harus menginstall beberapa bagian yang diperlukan:

- Setup Environtment:
    
    Berikut environtment yang harus disesuaikan teman-teman yang ada di file `.env` agar bisa terkoneksi dengan database:
    
    ```jsx
    DATABASE_PORT=
    DATABASE_HOST=
    DATABASE_USER=
    DATABASE_PASSWORD=
    DATABASE_NAME=
    DATABASE_MAX_OPEN_CONNECTION=10
    DATABASE_MAX_IDLE_CONNECTION=20
    ```
    
    sesuaikan dengan database kalian.
    
- **Menginstall Golang Migrate**
    
    Selanjutnya untuk bisa melakukan migrasi database teman-teman harus menginstall golang migrate dengan  menjalankan perintah berikut:
    
    ```jsx
    go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
    ```
    
     Kemudian Kalo sudah terinstall, tinggal menjalankan migrasinya dengan menjalankan peritah    ini diterminal:
    
    ```jsx
    migrate -database "postgres://<username>:<password>@<host>:<port>/<database name>?sslmode=disable" -path db/migrations up
    ```
    
    Untuk melihat cara penggunaan golang migrate bisa dilihat langsung didokumentasi resminya (https://github.com/golang-migrate/migrate)
    
- **Menginstall Golang Air (Optional)**
    
    Untuk menjalankan aplikasi ini bisa menggunakan golang air guna untuk mendapatkan fitur hot reload ketika development. Berikut cara penginstallannya:
    
    ```jsx
    go install github.com/air-verse/air@latest
    ```
    
    Pastikan tunggu sampai penginstallannya selesai
    

# **🚀 Menjalankan Aplikasi**

Setelah sudah mengkonfigurasi semua. Teman teman bisa menjalankan aplikasi ini dengan 2 cara:

1. Tanpa menggunakan golang Air
    
    Jalankan atau ketikan perintah ini diterminal:
    
    ```jsx
    go run main.go
    ```
    
2. Menggunakan golang Air:
    
    Jalankan atau ketikan perintah ini diterminal:
    
    ```jsx
    air
    ```
    

# **🔗 API Endpoints**

Berikut daftar endpoint yang tersedia pada aplikasi ini:

| **Method** | **Endpoint** | **Description** |
| --- | --- | --- |
| GET | `/api/check` | ✅ Check API berhasil berjalan |
| GET | `/api/swagger` | 📄 Buka dokumentasi API Swagger |
| GET | `/api/current-weather` | 📝 Mengambil data Cuaca saat ini |
| GET | `/api/history-weather` | 📝 Mengambil History cuaca  |
