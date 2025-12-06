# Go Parking - Sistem Manajemen Parkir

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Language](https://img.shields.io/badge/language-Go-00ADD8.svg)

## Daftar Isi

- [Deskripsi](#deskripsi)
- [Fitur](#fitur)
- [Persyaratan Sistem](#persyaratan-sistem)
- [Instalasi](#instalasi)
- [Penggunaan](#penggunaan)
- [Struktur Proyek](#struktur-proyek)
- [Perintah Tersedia](#perintah-tersedia)
- [Contoh Penggunaan](#contoh-penggunaan)
- [Sistem Perhitungan Biaya](#sistem-perhitungan-biaya)
- [Algoritma & Struktur Data](#algoritma--struktur-data)

---

## Deskripsi

**Go Parking** adalah aplikasi sistem manajemen parkir yang dibangun menggunakan bahasa pemrograman **Go (Golang)**. Aplikasi ini memungkinkan pengelolaan tempat parkir secara efisien dengan dukungan untuk operasi:

- Pemesanan slot parkir otomatis
- Pencatatan kendaraan masuk/keluar
- Perhitungan biaya parkir secara otomatis
- Pengecekan status tempat parkir

Aplikasi ini membaca perintah dari file input dan memproses setiap perintah secara sekuensial, menghasilkan output yang informatif.

---

## Fitur

### 1. **Manajemen Slot Parkir**

- Membuat tempat parkir dengan kapasitas tertentu
- Alokasi otomatis slot terdekat (slot number terendah)
- Pelacakan status ketersediaan setiap slot

### 2. **Operasi Kendaraan**

- **Parkir Kendaraan**: Menerima nomor plat dan mengalokasikan slot parkir
- **Keluarkan Kendaraan**: Mencatat waktu keluar dan menghitung biaya
- **Validasi Duplikat**: Mencegah parkir ganda untuk nomor plat yang sama

### 3. **Sistem Perhitungan Biaya**

- Biaya dasar: $10 untuk 2 jam pertama
- Biaya tambahan: $10 per jam setelahnya
- Perhitungan otomatis berdasarkan durasi parkir

### 4. **Pelacakan Waktu**

- Pencatatan waktu masuk otomatis (Unix timestamp)
- Perhitungan durasi parkir otomatis

### 5. **Laporan Status**

- Menampilkan semua kendaraan yang sedang parkir
- Format terstruktur dengan slot number dan nomor plat

### 6. **Validasi Input**

- Pemeriksaan perintah yang tidak valid
- Validasi parameter yang tepat
- Penanganan error yang informatif

---

## Persyaratan Sistem

- **Go**: Versi 1.25 atau lebih baru
- **OS**: Windows, macOS, atau Linux
- **RAM**: Minimal 512 MB
- **Penyimpanan**: Minimal 50 MB

---

## Instalasi

### 1. Clone atau Download Proyek

```bash
git clone <repository-url>
cd go-parking
```

### 2. Verifikasi Go Installation

```bash
go version
```

### 3. Download Dependencies (jika diperlukan)

```bash
go mod download
```

---

## Penggunaan

### Format Perintah

```bash
go run main.go <input_filename>
```

### Parameter

- `main.go`: File utama aplikasi Go Parking
- `<input_filename>`: Nama file input yang berisi perintah (file harus berada di folder `input/`)

### Contoh

```bash
go run main.go data.txt
```

Aplikasi akan membaca file `input/data.txt` dan memproses setiap perintah yang ada.

---

## Struktur Proyek

```
go-parking/
├── main.go                          # Entry point aplikasi
├── go.mod                           # Module definition
├── README.md                        # Dokumentasi ini
│
├── handler/
│   └── command_handler.go          # Handler untuk memproses perintah
│
├── models/
│   ├── car.go                      # Model data kendaraan
│   ├── parking_lot.go              # Model data tempat parkir
│   └── slot.go                     # Model data slot parkir
│
├── services/
│   ├── parking_service.go          # Logika bisnis manajemen parkir
│   └── calculator.go               # Logika perhitungan biaya
│
├── utils/
│   ├── parser.go                   # Parsing file input
│   └── validator.go                # Validasi input
│
└── input/
    └── data.txt                    # File contoh perintah
```

### Penjelasan File

| File                 | Fungsi                                                  |
| -------------------- | ------------------------------------------------------- |
| `main.go`            | Entry point, mengelola alur utama aplikasi              |
| `command_handler.go` | Mengurai dan mengarahkan perintah ke service yang tepat |
| `car.go`             | Struktur data untuk informasi kendaraan                 |
| `parking_lot.go`     | Struktur data untuk tempat parkir dan manajemen slot    |
| `slot.go`            | Struktur data untuk informasi slot individual           |
| `parking_service.go` | Implementasi logika parkir, keluarkan, dan status       |
| `calculator.go`      | Fungsi perhitungan biaya parkir                         |
| `parser.go`          | Membaca dan mengurai file input                         |
| `validator.go`       | Validasi input dan perintah                             |

---

## Perintah Tersedia

### 1. `create_parking_lot <capacity>`

Membuat tempat parkir dengan kapasitas tertentu.

**Parameter:**

- `capacity`: Jumlah slot parkir (integer positif)

**Contoh:**

```
create_parking_lot 6
```

**Output:**

```
Parking lot dengan kapasitas 6 slot berhasil dibuat
```

**Catatan:**

- Harus dijalankan pertama sebelum perintah lainnya
- Kapasitas harus berupa angka
- Slot diberi nomor dari 1 hingga capacity

---

### 2. `park <registration_number>`

Mempark kendaraan dengan nomor plat tertentu.

**Parameter:**

- `registration_number`: Nomor plat kendaraan (string)

**Contoh:**

```
park KA-01-HH-1234
```

**Output (Sukses):**

```
Allocated slot number: 1
```

**Output (Gagal - Parkir Penuh):**

```
Sorry, parking lot is full
```

**Output (Gagal - Duplikat):**

```
Error: Mobil KA-01-HH-1234 sudah parkir
```

**Fitur:**

- Alokasi slot otomatis dengan prioritas slot terendah
- Pencatatan waktu masuk otomatis
- Validasi kendaraan tidak boleh parkir dua kali

---

### 3. `leave <registration_number> <hours>`

Mengeluarkan kendaraan dan menghitung biaya parkir.

**Parameter:**

- `registration_number`: Nomor plat kendaraan
- `hours`: Durasi parkir dalam jam (integer positif)

**Contoh:**

```
leave KA-01-HH-1234 4
```

**Output (Sukses):**

```
Registration number KA-01-HH-1234 with Slot Number 1 is free with Charge $30
```

**Output (Gagal - Kendaraan Tidak Ditemukan):**

```
Registration number KA-01-HH-1234 not found
```

**Fitur:**

- Perhitungan biaya otomatis berdasarkan durasi
- Pembebasan slot untuk kendaraan lain
- Penghapusan catatan kendaraan dari database

---

### 4. `status`

Menampilkan status tempat parkir (daftar kendaraan yang sedang parkir).

**Parameter:**
Tidak ada

**Contoh:**

```
status
```

**Output (Ada Kendaraan):**

```
Slot No. Registration No.
1 KA-01-HH-1234
2 KA-01-HH-9999
3 KA-01-BB-0001
```

**Output (Parkir Kosong):**

```
Parking lot is empty
```

**Fitur:**

- Menampilkan hanya slot yang terisi
- Format terstruktur dan mudah dibaca
- Slot ditampilkan dalam urutan ascending

---

## Contoh Penggunaan

### File Input: `input/data.txt`

```
create_parking_lot 6
park KA-01-HH-1234
park KA-01-HH-9999
park KA-01-BB-0001
park KA-01-HH-7777
park KA-01-HH-2701
park KA-01-HH-3141
leave KA-01-HH-3141 4
status
park KA-01-P-333
park DL-12-AA-9999
leave KA-01-HH-1234 4
leave KA-01-BB-0001 6
leave DL-12-AA-9999 2
park KA-09-HH-0987
park CA-09-IO-1111
park KA-09-HH-0123
status
```

### Perintah Eksekusi

```bash
go run main.go data.txt
```

### Output Diharapkan

```
Allocated slot number: 1
Allocated slot number: 2
Allocated slot number: 3
Allocated slot number: 4
Allocated slot number: 5
Allocated slot number: 6
Registration number KA-01-HH-3141 with Slot Number 6 is free with Charge $10
Slot No. Registration No.
1 KA-01-HH-1234
2 KA-01-HH-9999
3 KA-01-BB-0001
4 KA-01-HH-7777
5 KA-01-HH-2701
Allocated slot number: 6
Allocated slot number: 2
Registration number KA-01-HH-1234 with Slot Number 1 is free with Charge $30
Registration number KA-01-BB-0001 with Slot Number 3 is free with Charge $50
Registration number DL-12-AA-9999 with Slot Number 2 is free with Charge $10
Allocated slot number: 1
Allocated slot number: 2
Allocated slot number: 3
Slot No. Registration No.
1 KA-09-HH-0987
2 CA-09-IO-1111
3 KA-09-HH-0123
4 KA-01-HH-7777
5 KA-01-HH-2701
6 KA-01-P-333
```

---

## Sistem Perhitungan Biaya

Sistem perhitungan biaya parkir menggunakan tarif progresif:

### Rumus Perhitungan

```
Jika durasi <= 2 jam:
  Biaya = $10

Jika durasi > 2 jam:
  Biaya = $10 + ($10 × (durasi - 2))
```

### Contoh Perhitungan

| Durasi | Perhitungan     | Biaya |
| ------ | --------------- | ----- |
| 1 jam  | -               | $10   |
| 2 jam  | -               | $10   |
| 3 jam  | $10 + ($10 × 1) | $20   |
| 4 jam  | $10 + ($10 × 2) | $30   |
| 5 jam  | $10 + ($10 × 3) | $40   |
| 6 jam  | $10 + ($10 × 4) | $50   |
| 8 jam  | $10 + ($10 × 6) | $70   |

### Fungsi di Code

```go
func CalculateCharge(hours int) int {
	if hours <= 2 {
		return 10
	}
	additionalHours := hours - 2
	return 10 + (additionalHours * 10)
}
```

---

## Algoritma & Struktur Data

### 1. MinHeap (Priority Queue)

**Tujuan:** Alokasi slot dengan prioritas slot terendah yang tersedia

**Implementasi:**

- Menggunakan `container/heap` dari Go standard library
- Menjaga slot yang tersedia dalam urutan ascending
- Kompleksitas waktu: O(log n) untuk push/pop

**Keuntungan:**

- Efisien dalam menemukan slot terdekat
- Optimal untuk sistem parkir besar
- Otomatis menjaga prioritas

### 2. Hash Map (Dictionary)

**Tujuan:** Akses cepat ke data kendaraan dan slot

**Implementasi:**

```go
Slots: map[int]*Slot           // Akses slot by number
Cars:  map[string]*Car         // Akses mobil by registration
```

**Kompleksitas waktu:** O(1) untuk lookup

### 3. Data Flow

```
Input File
    ↓
Parser (ReadCommandsFromFile)
    ↓
Command Handler (Handle)
    ↓
Parking Service (Park/Leave/GetStatus)
    ↓
Models (Car, Slot, ParkingLot)
    ↓
Output ke Console
```

### 4. Algoritma Alokasi Slot

```
1. Ambil slot terendah dari MinHeap
2. Validasi slot tersedia
3. Jika tidak ada slot: Return error "full"
4. Jika ada duplikat: Return error "sudah parkir"
5. Buat Car object dengan timestamp
6. Update Slot status
7. Masukkan ke Cars map
8. Return slot number yang dialokasikan
```

### 5. Algoritma Keluarkan Kendaraan

```
1. Cari Car di map dengan registration number
2. Jika tidak ditemukan: Return error "not found"
3. Hitung biaya dengan durasi yang diberikan
4. Tandai Slot sebagai available
5. Kembalikan slot ke MinHeap
6. Hapus Car dari map
7. Return informasi keluarnya + biaya
```

---

## Fitur Keamanan & Validasi

### Validasi Input

- ✅ Pengecekan jumlah parameter
- ✅ Validasi tipe data (kapasitas, jam harus integer)
- ✅ Pengecekan duplikat kendaraan
- ✅ Verifikasi kendaraan ada dalam database sebelum keluarkan

### Error Handling

- ✅ Parsing error pada file input
- ✅ Perintah tidak dikenali
- ✅ Parkir penuh
- ✅ Kendaraan tidak ditemukan
- ✅ Parameter tidak sesuai

### Fitur Tambahan

- ✅ Komentar dalam file input (dimulai dengan `#`)
- ✅ Pemangkasan whitespace otomatis
- ✅ Penanganan baris kosong

---

## Contoh Skenario

### Skenario 1: Normal Flow

```
create_parking_lot 3        → Parkir berkapasitas 3 slot dibuat
park KA-01-A-001           → Mobil A parkir di slot 1 → "Allocated slot number: 1"
park KA-01-B-002           → Mobil B parkir di slot 2 → "Allocated slot number: 2"
leave KA-01-A-001 2        → Mobil A keluar, biaya $10 → "...is free with Charge $10"
park KA-01-C-003           → Mobil C parkir di slot 1 → "Allocated slot number: 1"
status                     → Tampilkan status parkir
```

### Skenario 2: Parkir Penuh

```
create_parking_lot 2
park KA-01-A-001           → Slot 1 terisi
park KA-01-B-002           → Slot 2 terisi
park KA-01-C-003           → Error: "Sorry, parking lot is full"
```

### Skenario 3: Duplikat Parkir

```
create_parking_lot 3
park KA-01-A-001           → Sukses di slot 1
park KA-01-A-001           → Error: "Mobil KA-01-A-001 sudah parkir"
```

---

## Troubleshooting

### Error: "Error reading file: open ./input/data.txt: no such file or directory"

**Solusi:** Pastikan file input berada di folder `input/` dengan nama yang benar.

### Error: "Error: create_parking_lot memerlukan kapasitas"

**Solusi:** Format perintah benar: `create_parking_lot <capacity>`

### Error: "Error: kapasitas harus berupa angka"

**Solusi:** Kapasitas harus berupa angka bulat positif, contoh: `create_parking_lot 10`

### Error: "Error: create_parking_lot harus dijalankan terlebih dahulu"

**Solusi:** Jalankan `create_parking_lot` sebelum perintah lainnya.

### Error: "Error: park memerlukan nomor plat"

**Solusi:** Format perintah: `park <registration_number>`

---

## Performa

### Kompleksitas Waktu

| Operasi            | Kompleksitas |
| ------------------ | ------------ |
| Create Parking Lot | O(n)         |
| Park Car           | O(log n)     |
| Leave Car          | O(1)         |
| Get Status         | O(n)         |

**n = kapasitas parkir**

### Kompleksitas Ruang

- O(n) untuk menyimpan slot dan kendaraan
- Efisien untuk parkir dengan kapasitas besar

---

## Roadmap Fitur Masa Depan

- [ ] Fitur reserved parking untuk VIP
- [ ] Support untuk multiple parking lots
- [ ] Warna kendaraan tracking
- [ ] Database persistence (SQL/NoSQL)
- [ ] REST API interface
- [ ] Web dashboard
- [ ] Export laporan (CSV, PDF)
- [ ] Sistem pembayaran terintegrasi
- [ ] Mobile app

---

## Lisensi

Proyek ini dilisensikan di bawah lisensi MIT. Lihat file LICENSE untuk detail lebih lanjut.

---

## Kontribusi

Kontribusi sangat diterima! Silakan:

1. Fork repository
2. Buat feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit changes (`git commit -m 'Add some AmazingFeature'`)
4. Push ke branch (`git push origin feature/AmazingFeature`)
5. Buka Pull Request

---

## Kontak & Dukungan

Jika ada pertanyaan atau masalah, silakan buka issue di repository ini.

---

## Referensi & Pembelajaran

### Konsep Go yang Digunakan

- Packages dan Modules
- Structs dan Methods
- Interfaces (implicit)
- Error Handling
- File I/O
- Maps dan Slices
- Heap (Priority Queue)

### Sumber Belajar

- [Go Official Documentation](https://golang.org/doc/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://golang.org/doc/effective_go)

---

**Dibuat dengan ❤️ menggunakan Go**

Terakhir diupdate: Desember 2025
