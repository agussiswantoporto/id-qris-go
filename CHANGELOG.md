# Changelog
Semua perubahan penting pada proyek ini didokumentasikan di file ini.
Format mengikuti [Keep a Changelog](https://keepachangelog.com/id/1.1.0/)
dan proyek ini menganut [Semantic Versioning](https://semver.org/lang/id/).
## [1.0.1] - 2026-12-19
### Ditambahkan
- `docs/referensi.md` dan bagian Referensi di README: sumber ilmu, data, dan standar yang dipakai, termasuk tabel
  sumber logo dan golongan tarif (kalau relevan).
## [1.0.0] - 2026-12-19
### Ditambahkan
- Rilis pertama:
  `GenerateQris`, `ParseQris`, `IsQris`, `NormalisasiQris`, `JadikanDinamis`, `JadikanStatis`, `UbahNominal`,
  `AmbilMerchant`, `UbahMerchant`, dan `Crc16`.
- Mode ketat dan longgar (`WithLoose`, `WithMode`) dengan peringatan di `Qris.Warnings`.
- Pola Go: semua fungsi mengembalikan `(hasil, error)` dengan pesan error Bahasa Indonesia.
- Test golden (1320 kasus) buat menjaga perilaku tetap konsisten.
- Dokumentasi terpisah: `README.md`, `doc.go` (pkg.go.dev), dan folder `docs/` (panduan dan pengembangan).
