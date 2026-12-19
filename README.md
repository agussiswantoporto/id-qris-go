# id-qris-go

> Parse, validasi (CRC16), dan generate string QRIS (EMV QR Code Merchant-Presented) statis maupun dinamis, plus konversi statis ke dinamis. Tanpa dependency di luar pustaka standar Go.

[![Go Reference](https://pkg.go.dev/badge/github.com/agussiswantoporto/id-qris-go.svg)](https://pkg.go.dev/github.com/agussiswantoporto/id-qris-go)
![Go version](https://img.shields.io/badge/go-%3E%3D1.21-00ADD8?logo=go)
![license](https://img.shields.io/github/license/agussiswantoporto/id-qris-go.svg)
[![Saweria](https://img.shields.io/badge/Saweria-Traktir_Kopi-FAA307?style=flat)](https://saweria.co/agussiswantome)

Diuji dengan 1320 kasus uji (`golden_test.go`), termasuk pesan error.

```bash
go get github.com/agussiswantoporto/id-qris-go
```

## Langsung gas

```go
import "github.com/agussiswantoporto/id-qris-go"

// Bikin QRIS statis
static, _ := idqris.GenerateQris(idqris.GenerateOptions{
	MerchantName: "Toko Maju",
	MerchantCity: "Bandung",
	MCC:          "5812",
	NMID:         "ID1234567890123",
	Criteria:     "UMI",
})

// Jadikan dinamis dengan nominal Rp25.000
dynamic, _ := idqris.JadikanDinamis(static, idqris.ToDynamicOptions{Amount: 25000})

// Baca dan cek CRC
q, err := idqris.ParseQris(dynamic) // q.Type == idqris.Dynamic, q.Amount == "25000"
```

## Ringkasan API

| Fungsi | Buat apa |
| --- | --- |
| `GenerateQris(GenerateOptions)` | Bikin payload QRIS statis atau dinamis dengan CRC16 |
| `ParseQris(payload, ...ParseOption)` | Baca dan validasi payload (mode ketat atau `WithLoose()`) |
| `IsQris(payload, ...ParseOption)` | Cek valid atau nggak, langsung `bool` |
| `NormalisasiQris(payload)` | Bersihkan hasil scan atau copy-paste (spasi, newline, NBSP, BOM) |
| `JadikanDinamis(payload, ToDynamicOptions)` | Statis jadi dinamis dengan nominal, biaya, data tambahan |
| `JadikanStatis(payload)` | Dinamis jadi statis |
| `UbahNominal(payload, UpdateAmountOptions)` | Ganti nominal atau biaya QRIS dinamis |
| `AmbilMerchant(payload)` | Ringkasan data merchant |
| `UbahMerchant(payload, UpdateMerchantOptions)` | Ganti nama, kota, atau kode pos merchant |
| `Crc16(text)` | CRC16-CCITT 4 digit heksa |

Semua fungsi mengembalikan `error` (bukan panic) dengan pesan Bahasa Indonesia.

> Library ini menghasilkan **string** QRIS. Gambar QR-nya dibuat pakai pustaka QR pilihan Anda. Hasilnya bisa dipakai di [`fakturin-go`](https://github.com/agussiswantoporto/fakturin-go) lewat `PaymentQr`.

## Dokumentasi

| Dokumen | Isinya |
| --- | --- |
| [Referensi API di pkg.go.dev](https://pkg.go.dev/github.com/agussiswantoporto/id-qris-go) | Semua tipe, fungsi, opsi, dan contoh yang bisa dijalankan |
| [Panduan](docs/panduan.md) | Cara pakai lengkap per topik, dengan contoh |
| [Referensi dan sumber data](docs/referensi.md) | Dari mana data, standar, dan aturannya berasal |
| [Pengembangan](docs/pengembangan.md) | Struktur proyek, cara menjalankan test, fixture, dan alur rilis |
| [CHANGELOG](https://github.com/agussiswantoporto/id-qris-go/blob/main/CHANGELOG.md) | Riwayat perubahan |

## Referensi

Sumber ilmu dan data yang dipakai. Rincian tambahan (mis. tabel logo dan golongan tarif) ada di [docs/referensi.md](docs/referensi.md).

- [EMV QR Code Specification for Payment Systems (Merchant-Presented Mode)](https://www.emvco.com/emv-technologies/qr-codes/): spesifikasi dasar format TLV dan tag.
- [QRIS di Bank Indonesia](https://www.bi.go.id/id/fungsi-utama/sistem-pembayaran/qris/default.aspx): standar QRIS nasional.

## Kompatibilitas

- **Go** 1.21 atau lebih baru.
- **Platform** Linux, macOS, dan Windows (tanpa cgo).
- **Dependency** hanya pustaka standar Go.

## Buat ngoprek

```bash
git clone https://github.com/agussiswantoporto/id-qris-go.git
cd id-qris-go
go vet ./...
go test ./...
```

Struktur proyek, fixture uji, dan alur rilis ada di [docs/pengembangan.md](docs/pengembangan.md).

## Mau nyumbang?

Boleh banget. Fork, bikin branch, tambahin kode dan test, pastikan `gofmt`, `go vet`, dan `go test ./...` lolos, lalu bikin pull request. Ada ide atau bug? Buka [issue](https://github.com/agussiswantoporto/id-qris-go/issues).

## Dukung proyek ini

Library ini gratis dan bebas dipakai. Kalau kebetulan ngebantu, mau traktir kopi lewat [Saweria](https://saweria.co/agussiswantome) juga boleh, makasih banyak. ☕

<p align="center">
  <a href="https://saweria.co/agussiswantome">
    <img src="https://cdn.jsdelivr.net/gh/agussiswantoporto/id-qris-go@main/icons/saweria.png" alt="Traktir kopi lewat Saweria" width="360" />
  </a>
</p>

<p align="center">
  <a href="https://saweria.co/agussiswantome"><b>saweria.co/agussiswantome</b></a>
</p>

## Lisensi

[MIT](https://github.com/agussiswantoporto/id-qris-go/blob/main/LICENSE) — pakai bebas, gratis.
