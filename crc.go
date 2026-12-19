package idqris

import "fmt"

// Crc16 menghitung CRC16-CCITT (poly 0x1021, init 0xFFFF) dari teks sebagai UTF-8, hasil 4 digit heksa huruf besar.
func Crc16(text string) string {
	crc := uint16(0xffff)
	for _, b := range []byte(text) {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return fmt.Sprintf("%04X", crc)
}
