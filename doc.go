// Package idqris mem-parse, memvalidasi (CRC16), dan membuat string QRIS (EMV QR Code Merchant-Presented)
// statis maupun dinamis, plus konversi statis ke dinamis. Tanpa dependency di luar pustaka standar Go.
//
// Ini adalah port Go dari paket npm id-qris (https://www.npmjs.com/package/id-qris) dengan perilaku yang
// sama. Hasilnya diuji terhadap ribuan kasus dari paket npm aslinya, termasuk pesan error.
//
// Paket ini menghasilkan string QRIS. Gambar QR-nya dibuat pakai pustaka QR pilihan Anda.
//
// # Langsung gas
//
//	static, _ := idqris.GenerateQris(idqris.GenerateOptions{
//		MerchantName: "Toko Maju", MerchantCity: "Bandung", MCC: "5812",
//		NMID: "ID1234567890123", Criteria: "UMI",
//	})
//	dynamic, _ := idqris.JadikanDinamis(static, idqris.ToDynamicOptions{Amount: 25000})
//	q, err := idqris.ParseQris(dynamic) // q.Type == idqris.Dynamic, q.Amount == "25000"
//
// # Fungsi
//
//   - [GenerateQris]: membuat payload statis atau dinamis.
//   - [ParseQris], [IsQris]: membaca dan memvalidasi. Mode ketat (bawaan) atau [WithLoose].
//   - [NormalisasiQris]: membersihkan hasil scan atau copy-paste.
//   - [JadikanDinamis], [JadikanStatis], [UbahNominal]: konversi dan ganti nominal.
//   - [AmbilMerchant], [UbahMerchant]: baca dan ubah data merchant.
//   - [Crc16]: CRC16-CCITT (poly 0x1021, init 0xFFFF).
//
// # Nominal dan biaya
//
// Nominal (Amount) boleh string desimal ("12500.50") atau angka (int, float64, dan seterusnya). Titik buat
// desimal, maksimal dua angka di belakang koma, tanpa pemisah ribuan. Biaya layanan ([Fee]) ada tiga jenis:
// [FeePrompt] (pembeli mengisi), [FeeFixed] (nominal tetap), dan [FeePercent] (persen).
//
// # Opsional dan kosong
//
// Go tidak membedakan "tidak diisi" dan string kosong. Field string yang kosong berarti tidak diisi. Opsi yang
// bisa dihapus memakai pointer atau flag, misalnya [UpdateMerchantOptions] dan [UpdateAmountOptions].
//
// # Error
//
// Tidak ada fungsi yang panic. Semua mengembalikan error dengan pesan Bahasa Indonesia yang sama dengan versi npm.
//
// # Dokumentasi lain
//
// Panduan per topik ada di folder docs/ (https://github.com/agussiswantoporto/id-qris-go/tree/main/docs):
// panduan.md dan migrasi-dari-npm.md.
package idqris
