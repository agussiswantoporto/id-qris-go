# Migrasi dari versi npm

`id-qris-go` adalah port Go dari [`id-qris`](https://www.npmjs.com/package/id-qris). Fiturnya sama. Yang berbeda cuma bentuk API supaya natural di Go.

## Fungsi

| npm | Go |
| --- | --- |
| `generateQris({ ... })` | `GenerateQris(idqris.GenerateOptions{ ... })` |
| `parseQris(s)` → `{ valid, ... }` | `ParseQris(s)` → `(*Qris, error)` |
| `parseQris(s, { mode: "loose" })` | `ParseQris(s, idqris.WithLoose())` (atau `WithMode("loose")`) |
| `isQris(s)` | `IsQris(s)` |
| `normalisasiQris(s)` | `NormalisasiQris(s)` (tidak mengembalikan error) |
| `jadikanDinamis(s, { amount })` | `JadikanDinamis(s, idqris.ToDynamicOptions{ Amount: ... })` |
| `jadikanStatis(s)` | `JadikanStatis(s)` |
| `ubahNominal(s, { amount, fee })` | `UbahNominal(s, idqris.UpdateAmountOptions{ ... })` |
| `ubahNominal(s, { fee: null })` | `UbahNominal(s, idqris.UpdateAmountOptions{ RemoveFee: true })` |
| `ambilMerchant(s)` → `Merchant \| null` | `AmbilMerchant(s)` → `(*Merchant, error)` |
| `ubahMerchant(s, { merchantName, postalCode: null })` | `UbahMerchant(s, idqris.UpdateMerchantOptions{ MerchantName: idqris.String("..."), RemovePostalCode: true })` |
| `crc16(s)` | `Crc16(s)` |

## Konstanta

| npm | Go |
| --- | --- |
| `QRIS_GUI`, `QRIS_CURRENCY`, `QRIS_COUNTRY` | `idqris.GUI`, `idqris.Currency`, `idqris.Country` |
| `QRIS_STATIC`, `QRIS_DYNAMIC` | `idqris.InitStatic`, `idqris.InitDynamic` |
| `QRIS_CRITERIA` | `idqris.Criteria` |

## Opsional vs kosong

Go nggak membedakan "tidak diisi" dan string kosong. Field string yang kosong (`PostalCode`, `NMID`, `Additional.Purpose`, dan seterusnya) berarti tidak diisi. Buat opsi yang bisa "dihapus" dipakai pointer (`MerchantName *string`) atau flag (`RemoveFee`, `RemovePostalCode`).

## Mode

Mode ketat adalah bawaan. `WithMode("bogus")` menghasilkan error `Mode harus "strict" atau "loose"`, sama seperti versi npm.

## Pola umum

| npm (TypeScript) | Go |
| --- | --- |
| `{ valid: true, ... } \| { valid: false, error }` | `(hasil, error)`, `error` berisi pesan Bahasa Indonesia yang sama |
| Objek opsi `{ decimals: 2 }` | Functional options atau struct opsi |
| `number \| string \| bigint` | `Amount` (`any`): string desimal, semua tipe integer, float, `*big.Int` |
| Fungsi yang `throw` | Fungsi yang mengembalikan `error` (tidak ada `panic`) |
| `camelCase` | `PascalCase` (diekspor) |
| Sub-path (`pkg/validate`) | Satu package (atau sub-package kalau disebutkan) |
