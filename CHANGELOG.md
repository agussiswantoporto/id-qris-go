# Changelog
Semua perubahan penting pada proyek ini didokumentasikan di file ini.
Format mengikuti [Keep a Changelog](https://keepachangelog.com/id/1.1.0/)
dan proyek ini menganut [Semantic Versioning](https://semver.org/lang/id/).
## [1.0.0] - 2026-12-19
### Ditambahkan
- Port Go dari paket npm [id-qris](https://www.npmjs.com/package/id-qris) 1.0.6 dengan perilaku yang sama:
  `GenerateQris`, `ParseQris`, `IsQris`, `NormalisasiQris`, `JadikanDinamis`, `JadikanStatis`, `UbahNominal`,
  `AmbilMerchant`, `UbahMerchant`, dan `Crc16`.
- Mode ketat dan longgar (`WithLoose`, `WithMode`) dengan peringatan di `Qris.Warnings`.
- Pola Go: semua fungsi mengembalikan `(hasil, error)` dengan pesan error Bahasa Indonesia yang sama dengan versi npm.
- Test golden (1320 kasus) dari paket npm, buat memastikan hasilnya sama persis.
- Dokumentasi terpisah: `README.md`, `doc.go` (pkg.go.dev), dan folder `docs/`.
