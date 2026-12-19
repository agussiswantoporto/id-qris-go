# Pengembangan id-qris-go

Dokumen ini untuk Anda yang mau ikut mengembangkan atau merilis paket ini. Cara pakainya ada di [panduan](panduan.md).

## Struktur proyek

| Berkas | Isinya |
| --- | --- |
| `types.go` | Tipe, konstanta, dan opsi |
| `internal.go` | Pembaca dan penulis TLV, normalisasi nominal dan biaya |
| `crc.go` | CRC16-CCITT |
| `parse.go` | `ParseQris`, `IsQris`, `NormalisasiQris` |
| `generate.go` | `GenerateQris` |
| `convert.go` | `JadikanDinamis`, `JadikanStatis`, `UbahNominal` |
| `merchant.go` | `AmbilMerchant`, `UbahMerchant` |
| `golden_test.go` | Test golden dari `testdata/golden.json` |
| `example_test.go` | Contoh yang dijalankan sebagai test |
| `doc.go` | Dokumentasi paket (tampil di pkg.go.dev) |
| `docs/` | Panduan dan dokumen ini |
| `.github/workflows/ci.yml` | CI: `gofmt`, `go vet`, dan `go test -race -cover` di Go 1.21 dan versi stabil |

## Menjalankan test

```bash
go vet ./...
go test -race -cover ./...
gofmt -l .        # harus kosong
```

Semua contoh di `example_test.go` ikut dijalankan sebagai test, jadi `// Output:` di sana harus selalu benar.

## Test golden

`golden_test.go` membandingkan hasil fungsi dengan `testdata/golden.json`, termasuk pesan error. Fixture berisi sekitar 1320 kasus yang mencakup input normal, tepi, dan salah. Kalau perilaku sengaja diubah, buat ulang fixture:

```bash
cd testdata/gen && npm i && node golden.mjs
go test ./...
```

Skrip pembuat fixture ada di `testdata/gen` dan butuh Node.js. Fixture dihasilkan dari implementasi acuan dengan nama yang sama, supaya perilaku kedua implementasi tetap seragam. Periksa `git diff testdata/golden.json` sebelum commit, jangan membuat ulang fixture hanya supaya test hijau.

## Gaya kode

- Format dengan `gofmt`. Komentar dokumentasi ditulis dalam Bahasa Indonesia dengan awalan nama simbol, sesuai konvensi Go.
- Fungsi publik mengembalikan `error` dengan pesan Bahasa Indonesia. Jangan `panic` buat input pengguna.
- Tambahkan contoh di `example_test.go` buat fungsi publik baru supaya muncul di pkg.go.dev.
- Perubahan yang terlihat pengguna dicatat di `CHANGELOG.md` (format Keep a Changelog).

## Alur rilis

Paket Go dirilis lewat git tag, tanpa registry khusus.

1. Pastikan `go vet ./...` dan `go test -race ./...` lolos, dan `CHANGELOG.md` sudah diperbarui.
2. Commit, lalu beri tag versi semver: `git tag v1.0.1 && git push origin main v1.0.1`.
3. Pengguna memasang dengan `go get github.com/agussiswantoporto/id-qris-go@v1.0.1`. Halaman [pkg.go.dev](https://pkg.go.dev/github.com/agussiswantoporto/id-qris-go) memuat dokumentasinya otomatis setelah tag pertama diminta (mis. lewat `go get` atau tombol "Request" di pkg.go.dev).

Perubahan yang merusak kompatibilitas butuh versi mayor baru (`v2.0.0`), dan path modul harus berakhiran `/v2`.
