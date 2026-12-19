package idqris_test

import (
	"fmt"

	idqris "github.com/agussiswantoporto/id-qris-go"
)

func ExampleGenerateQris() {
	payload, _ := idqris.GenerateQris(idqris.GenerateOptions{
		MerchantName: "Toko Maju",
		MerchantCity: "Bandung",
		MCC:          "5812",
		NMID:         "ID1234567890123",
		Criteria:     "UMI",
	})
	fmt.Println(payload)
	// Output:
	// 00020101021151440014ID.CO.QRIS.WWW0215ID12345678901230303UMI5204581253033605802ID5909Toko Maju6007Bandung630400AF
}

func ExampleJadikanDinamis() {
	static, _ := idqris.GenerateQris(idqris.GenerateOptions{
		MerchantName: "Toko Maju", MerchantCity: "Bandung", MCC: "5812", NMID: "ID1234567890123", Criteria: "UMI",
	})
	dynamic, _ := idqris.JadikanDinamis(static, idqris.ToDynamicOptions{Amount: 25000})
	fmt.Println(dynamic)
	// Output:
	// 00020101021251440014ID.CO.QRIS.WWW0215ID12345678901230303UMI5204581253033605405250005802ID5909Toko Maju6007Bandung63046A8D
}

func ExampleParseQris() {
	q, err := idqris.ParseQris("00020101021251440014ID.CO.QRIS.WWW0215ID12345678901230303UMI5204581253033605405250005802ID5909Toko Maju6007Bandung63046A8D")
	fmt.Println(err, q.Type, q.MerchantName, q.Amount, q.NMID)

	_, err = idqris.ParseQris("00020101021151440014ID.CO.QRIS.WWW0215ID12345678901230303UMI5204581253033605802ID5909Toko Maju6007Bandung63040000")
	fmt.Println(err)
	// Output:
	// <nil> dynamic Toko Maju 25000 ID1234567890123
	// CRC nggak cocok: di payload 0000, hasil hitung 00AF
}

func ExampleUbahMerchant() {
	static, _ := idqris.GenerateQris(idqris.GenerateOptions{
		MerchantName: "Toko Maju", MerchantCity: "Bandung", MCC: "5812", NMID: "ID1234567890123", Criteria: "UMI",
	})
	updated, _ := idqris.UbahMerchant(static, idqris.UpdateMerchantOptions{MerchantName: idqris.String("Toko Baru")})
	m, _ := idqris.AmbilMerchant(updated)
	fmt.Println(m.Name, m.City)
	// Output:
	// Toko Baru Bandung
}

func ExampleCrc16() {
	fmt.Println(idqris.Crc16("123456789"))
	// Output:
	// 29B1
}
