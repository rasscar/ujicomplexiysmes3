# Log Pengujian Algoritma Mutasi
## Perbandingan Program Iteratif dan Rekursif

## Informasi Umum
- Dataset: 1683 data
- Program: `iteratif.go` dan `rekursif.go`
- Proses:
  - A = Cek Tingkat Mutasi Keseluruhan (`1 -> n`, parent = elemen pertama)
  - B = Cek Tingkat Mutasi Semua-Pasangan (`n -> n`)
- Waktu ditampilkan sesuai output asli program.
- Kolom `ms` mengikuti output `Dalam milidetik`.
- Beberapa sesi rekursif dihentikan dengan `exit status 0xc000013a` / interupsi, sehingga tidak menghasilkan nilai mutasi dan waktu.

---

## 1. Ringkasan Hasil Iteratif

| n | Proses | Mutasi | Waktu Eksekusi | ms |
|---:|:---:|---:|---:|---:|
| 10 | A | 0.998655 | 0s | 0 |
| 10 | B | 0.618372 | 1.0233ms | 1 |
| 20 | A | 0.998971 | 0s | 0 |
| 20 | B | 0.593753 | 7.8897ms | 7 |
| 50 | A | 0.999033 | 0s | 0 |
| 50 | B | 0.547893 | 58.9216ms | 58 |
| 100 | A | 0.998911 | 594.4µs | 0 |
| 100 | B | 0.540764 | 189.5833ms | 189 |
| 200 | A | 0.998978 | 1.388ms | 1 |
| 200 | B | 0.571355 | 1.1002425s | 1100 |
| 500 | A | 0.999099 | 3.6444ms | 3 |
| 500 | B | 0.584389 | 9.1567674s | 9156 |
| 1000 | A | 0.999116 | 6.718ms | 6 |
| 1000 | B | 0.591994 | 40.6020936s | 40602 |

Catatan: Setelah `n=1000 B`, program berhenti pada prompt `Lanjut iterasi berikutnya? (y/n):` tanpa input lanjutan.

---

## 2. Ringkasan Hasil Rekursif

| Sesi | n | Proses | Mutasi | Waktu Eksekusi | ms | Status |
|:---:|---:|:---:|---:|---:|---:|---|
| R1 | 10 | A | 0.998655 | 20.0717ms | 20 | Selesai |
| R1 | 10 | B | 0.618372 | 6.0973205s | 6097 | Selesai |
| R1 | 100 | A | 0.998911 | 265.8165ms | 265 | Selesai |
| R1 | 100 | B | - | - | - | Dihentikan: `exit status 0xc000013a` |
| R2 | 30 | B | 0.559879 | 2m43.1738507s | 163173 | Selesai |
| R3 | 20 | A | 0.998971 | 63.033ms | 63 | Selesai |
| R3 | 20 | B | 0.593753 | 1m5.1961881s | 65196 | Selesai |
| R3 | 50 | A | 0.999033 | 155.3341ms | 155 | Selesai |
| R3 | 50 | B | 0.547893 | 8m13.334705s | 493334 | Selesai |
| R4 | 200 | A | 0.998978 | 713.356ms | 713 | Selesai |
| R4 | 500 | A | 0.999099 | 1.9897926s | 1989 | Selesai |
| R4 | 1000 | A | 0.999116 | 4.2309322s | 4230 | Selesai |
| R5 | 25 | B | 0.577850 | 1m57.5632337s | 117563 | Selesai |

### Event Khusus Rekursif
- Sesi R1, `n=100 B`: program dihentikan sebelum hasil keluar dengan `exit status 0xc000013a`.
- Sesi R2, `n=30 B`: setelah hasil keluar, muncul pesan:
  - `Input tidak valid! Harap masukkan 'y' atau 'n'.`
  - Lalu program dihentikan dengan `exit status 0xc000013a`.
- Sesi R3 berakhir pada prompt `Lanjut iterasi berikutnya? (y/n):` tanpa input lanjutan.
- Sesi R4 berakhir pada prompt `Lanjut iterasi berikutnya? (y/n):` tanpa input lanjutan.
- Sesi R5 berakhir pada prompt `Lanjut iterasi berikutnya? (y/n):` tanpa input lanjutan.

---

## 3. Perbandingan Nilai Mutasi Iteratif vs Rekursif

### Proses A: `1 -> n`

| n | Iteratif | Rekursif | Catatan |
|---:|---:|---:|---|
| 10 | 0.998655 | 0.998655 | Sama |
| 20 | 0.998971 | 0.998971 | Sama |
| 50 | 0.999033 | 0.999033 | Sama |
| 100 | 0.998911 | 0.998911 | Sama |
| 200 | 0.998978 | 0.998978 | Sama |
| 500 | 0.999099 | 0.999099 | Sama |
| 1000 | 0.999116 | 0.999116 | Sama |

### Proses B: `n -> n`

| n | Iteratif | Rekursif | Catatan |
|---:|---:|---:|---|
| 10 | 0.618372 | 0.618372 | Sama |
| 20 | 0.593753 | 0.593753 | Sama |
| 25 | - | 0.577850 | Hanya rekursif |
| 30 | - | 0.559879 | Hanya rekursif |
| 50 | 0.547893 | 0.547893 | Sama |
| 100 | 0.540764 | - | Rekursif dihentikan |
| 200 | 0.571355 | - | Tidak ada hasil rekursif |
| 500 | 0.584389 | - | Tidak ada hasil rekursif |
| 1000 | 0.591994 | - | Tidak ada hasil rekursif |

---

## 4. Kesimpulan Log
- Untuk `n` dan proses yang sama, nilai mutasi iteratif dan rekursif identik.
- Perbedaan utama terlihat pada waktu eksekusi: program rekursif jauh lebih lambat, terutama pada proses B (`n -> n`).
- Beberapa sesi rekursif tidak selesai karena interupsi `exit status 0xc000013a`.
- Proses B rekursif pada `n=100` tidak menghasilkan nilai karena dihentikan sebelum selesai.
