# Panduan id-qris-go

Panduan per topik. Daftar lengkap tipe dan fungsi ada di [pkg.go.dev](https://pkg.go.dev/github.com/agussiswantoporto/id-qris-go).

## Daftar isi

- [Install](#install)
- [Apa itu payload QRIS](#apa-itu-payload-qris)
- [Membuat QRIS](#membuat-qris)
- [Membaca dan memvalidasi](#membaca-dan-memvalidasi)
- [Mode ketat dan longgar](#mode-ketat-dan-longgar)
- [Statis ke dinamis](#statis-ke-dinamis)
- [Mengubah nominal dan biaya](#mengubah-nominal-dan-biaya)
- [Mengubah data merchant](#mengubah-data-merchant)
- [Membersihkan hasil scan](#membersihkan-hasil-scan)
- [Daftar tag](#daftar-tag)
- [Membuat gambar QR](#membuat-gambar-qr)
- [Penanganan error](#penanganan-error)
- [Referensi](#referensi)
- [Tanya jawab](#tanya-jawab)

## Install

```bash
go get github.com/agussiswantoporto/id-qris-go
```

Butuh Go 1.21 atau lebih baru. Tidak ada dependency di luar pustaka standar.

```go
import idqris "github.com/agussiswantoporto/id-qris-go"
```

## Apa itu payload QRIS

QRIS adalah QR code pembayaran Indonesia berbasis standar EMV QR Code Merchant-Presented. Isi QR berupa satu string yang tersusun dari bagian TLV (tag 2 digit, panjang 2 digit, lalu nilai) dan ditutup CRC16 di tag 63. Paket ini membaca, memvalidasi, membuat, dan mengubah string itu. Gambar QR-nya dibuat pakai pustaka QR.

Dua jenis QRIS:
- **Statis** (tag 01 = `11`): tanpa nominal, pembeli mengisi sendiri.
- **Dinamis** (tag 01 = `12`): membawa nominal, dan bisa membawa biaya layanan.

## Membuat QRIS

Template merchant bisa lewat **NMID** (template QRIS nasional, GUI `ID.CO.QRIS.WWW`) atau lewat **acquirer** (GUI milik penyelenggara). Minimal isi salah satu.

```go
// Lewat NMID
payload, err := idqris.GenerateQris(idqris.GenerateOptions{
	MerchantName: "Toko Maju", // 1 sampai 25 karakter ASCII
	MerchantCity: "Bandung",   // 1 sampai 15 karakter
	MCC:          "5812",      // 4 digit
	NMID:         "ID1234567890123",
	Criteria:     "UMI",       // UMI, UKE, UME, URE, UBE (opsional, butuh NMID)
})

// Lewat acquirer
payload, err = idqris.GenerateQris(idqris.GenerateOptions{
	MerchantName: "Toko Maju", MerchantCity: "Bandung", MCC: "5812",
	Acquirer: &idqris.AcquirerInput{
		GUI: "COM.EXAMPLE.WWW", MerchantID: "M12345", PAN: "9360001234567890",
		Tag: 26, // 26 sampai 50, bawaan 26
	},
})
```

QRIS dinamis dengan nominal, biaya, dan data tambahan:

```go
payload, err := idqris.GenerateQris(idqris.GenerateOptions{
	MerchantName: "Toko Maju", MerchantCity: "Bandung", MCC: "5812", NMID: "ID1234567890123",
	Amount: "12500.50", // string desimal atau angka. Mengisi Amount otomatis membuatnya dinamis
	Fee:    &idqris.Fee{Type: idqris.FeePercent, Percent: 2.5},
	PostalCode: "40123",
	Additional: &idqris.Additional{BillNumber: "INV001", Purpose: "Pembayaran"},
})
```

Aturan:
- Nominal: titik buat desimal, maksimal dua desimal, tanpa pemisah ribuan, lebih dari nol, maksimal 13 karakter. `"1.000"` ditolak karena kelihatan seperti pemisah ribuan.
- Biaya layanan: `FeePrompt` (pembeli mengisi), `FeeFixed` (isi `Amount`), `FeePercent` (isi `Percent`, di atas 0 dan di bawah 100).
- QRIS statis nggak boleh punya nominal atau biaya, dan QRIS dinamis wajib punya nominal.
- Data tambahan (`Additional`): `BillNumber`, `Mobile`, `StoreLabel`, `LoyaltyNumber`, `ReferenceLabel`, `CustomerLabel`, `TerminalLabel`, `Purpose`. Masing-masing maksimal 25 karakter ASCII.

## Membaca dan memvalidasi

```go
q, err := idqris.ParseQris(payload)
if err != nil {
	log.Println(err) // mis. "CRC nggak cocok: di payload 0000, hasil hitung 00AF"
	return
}
q.Type         // idqris.Static atau idqris.Dynamic
q.MerchantName // "Toko Maju"
q.Amount       // "25000" (kosong kalau statis)
q.Fee          // *FeeParsed, nil kalau nggak ada
q.NMID         // dari template NMID
q.Acquirers    // template acquirer lain
q.Additional   // data tambahan (tag 62)
q.Fields       // semua field level atas
q.CRC          // CRC di payload
```

`idqris.IsQris(payload)` mengembalikan `bool` kalau cuma perlu tahu valid atau nggak.

Yang dicek: format TLV, tag ganda, CRC16, versi format (`00` = `01`), jenis (`01`), MCC 4 digit, mata uang `360`, negara `ID`, nama dan kota merchant, nominal, biaya, dan keberadaan template merchant.

## Mode ketat dan longgar

Mode ketat (bawaan) menolak semua pelanggaran. Mode longgar menurunkan pelanggaran ringan jadi peringatan di `Qris.Warnings`:

```go
q, err := idqris.ParseQris(payload, idqris.WithLoose())
for _, w := range q.Warnings {
	log.Println("peringatan:", w)
}
```

Pelanggaran yang jadi peringatan di mode longgar: nama merchant di atas 25 karakter, kota merchant di atas 15 karakter, template merchant yang rusak atau nggak punya GUI, dan data tambahan (tag 62) yang rusak. Selebihnya (CRC salah, tag wajib hilang, dan sebagainya) tetap error.

## Statis ke dinamis

```go
dynamic, err := idqris.JadikanDinamis(static, idqris.ToDynamicOptions{
	Amount: 25000,
	Fee:    &idqris.Fee{Type: idqris.FeeFixed, Amount: 500},
	Additional: &idqris.Additional{BillNumber: "INV001"},
})

static2, err := idqris.JadikanStatis(dynamic) // nominal dan biaya dibuang
```

CRC dihitung ulang otomatis. QRIS asalnya harus valid, kalau nggak hasilnya `QRIS nggak valid: ...`.

## Mengubah nominal dan biaya

Cuma untuk QRIS dinamis:

```go
p, err := idqris.UbahNominal(dynamic, idqris.UpdateAmountOptions{Amount: "30000.5"})
p, err = idqris.UbahNominal(dynamic, idqris.UpdateAmountOptions{Fee: &idqris.Fee{Type: idqris.FeePrompt}})
p, err = idqris.UbahNominal(dynamic, idqris.UpdateAmountOptions{RemoveFee: true}) // hapus biaya
```

`Amount` yang nil dan `Fee` yang nil berarti nggak diubah. Minimal salah satu harus diisi.

## Mengubah data merchant

```go
m, err := idqris.AmbilMerchant(payload) // Name, City, PostalCode, MCC, NMID, Criteria

p, err := idqris.UbahMerchant(payload, idqris.UpdateMerchantOptions{
	MerchantName: idqris.String("Toko Baru"),
	MerchantCity: idqris.String("Jakarta"),
	PostalCode:   idqris.String("12345"),
})
p, err = idqris.UbahMerchant(payload, idqris.UpdateMerchantOptions{RemovePostalCode: true})
```

Pointer yang nil berarti nggak diubah. `idqris.String("...")` membantu membuat pointer ke string.

## Membersihkan hasil scan

Hasil scan atau copy-paste sering membawa spasi, newline, tab, NBSP, zero-width space, atau BOM:

```go
clean := idqris.NormalisasiQris(" \n00020101...6304ABCD\t")
```

`ParseQris` sudah memanggil pembersihan ini sendiri, jadi cukup dipakai kalau Anda butuh string bersihnya.

## Daftar tag

| Tag | Isi |
| --- | --- |
| `00` | Versi format (`01`) |
| `01` | Jenis: `11` statis, `12` dinamis |
| `26` sampai `51` | Template merchant (acquirer, atau NMID di `51`) |
| `52` | MCC (kode kategori merchant) |
| `53` | Mata uang (`360`) |
| `54` | Nominal |
| `55` | Jenis biaya: `01` prompt, `02` tetap, `03` persen |
| `56` | Biaya tetap |
| `57` | Biaya persen |
| `58` | Negara (`ID`) |
| `59` | Nama merchant |
| `60` | Kota merchant |
| `61` | Kode pos |
| `62` | Data tambahan (sub-tag `01` sampai `08`) |
| `63` | CRC16 |

## Membuat gambar QR

Paket ini berhenti di string payload. Untuk gambar, pakai pustaka QR, misalnya `github.com/skip2/go-qrcode`:

```go
import qrcode "github.com/skip2/go-qrcode"

png, err := qrcode.Encode(payload, qrcode.Medium, 512)
```

Kalau Anda memakai [`fakturin-go`](https://github.com/agussiswantoporto/fakturin-go), hasil gambarnya bisa dikirim ke invoice lewat `PaymentQr` (URL atau data URI).

## Penanganan error

Tidak ada fungsi yang `panic`. Semua mengembalikan `error` dengan pesan Bahasa Indonesia:

```go
_, err := idqris.GenerateQris(idqris.GenerateOptions{ /* ... */ Amount: "1.000" })
// Nominal kelihatannya pakai titik sebagai pemisah ribuan: "1.000". Tulis tanpa pemisah, misalnya "1000"
```

## Referensi

Sumber ilmu dan data yang dipakai ada di [referensi](referensi.md).

## Tanya jawab

**Apakah paket ini membuat gambar QR?**
Tidak. Paket ini membuat dan memvalidasi **string** payload. Gambar QR dibuat pakai pustaka QR pilihan Anda.

**Bedanya mode ketat dan longgar?**
Mode ketat menolak semua pelanggaran. Mode longgar (`WithLoose`) menurunkan pelanggaran ringan (nama atau kota merchant terlalu panjang, template merchant rusak, data tambahan rusak) jadi peringatan di `Qris.Warnings`. CRC salah dan tag wajib yang hilang tetap error.

**Kenapa nominal `"1.000"` ditolak?**
Titik di sini dibaca sebagai desimal, sedangkan `1.000` kelihatan seperti pemisah ribuan. Tulis `"1000"` atau `"1000.00"`.

**Apakah CRC dihitung ulang saat mengubah QRIS?**
Ya. Semua fungsi yang mengubah payload (`JadikanDinamis`, `UbahNominal`, `UbahMerchant`, dan seterusnya) menghitung CRC16 baru.
