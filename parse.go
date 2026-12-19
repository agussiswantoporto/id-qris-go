package idqris

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	hex4Re       = regexp.MustCompile(`^[0-9A-Fa-f]{4}$`)
	mccRe        = regexp.MustCompile(`^\d{4}$`)
	nominalRe    = regexp.MustCompile(`^\d{1,13}(\.\d{1,2})?$`)
	percentTagRe = regexp.MustCompile(`^\d{1,2}(\.\d{1,2})?$`)
)

func toRecord(fields []Field) map[string]string {
	rec := make(map[string]string, len(fields))
	for _, f := range fields {
		rec[f.Tag] = f.Value
	}
	return rec
}

// ParseQris membaca dan memvalidasi payload QRIS (EMV QR Code Merchant-Presented): format TLV, CRC16, dan
// tag wajib. Mode ketat (bawaan) menolak pelanggaran. Mode loose (WithLoose) menurunkan pelanggaran ringan jadi
// peringatan di Qris.Warnings. Error berisi pesan Bahasa Indonesia yang sama dengan versi npm.
func ParseQris(payload string, opts ...ParseOption) (*Qris, error) {
	var cfg parseConfig
	for _, o := range opts {
		o(&cfg)
	}
	fail := func(msg string) (*Qris, error) { return nil, errors.New(msg) }
	if cfg.badMode {
		return fail(`Mode harus "strict" atau "loose"`)
	}
	loose := cfg.loose
	warnings := []string{}

	text := cleanPayload(payload)
	if text == "" {
		return fail("Payload QRIS kosong")
	}
	if !printableOnly.MatchString(text) {
		return fail("Payload QRIS hanya boleh berisi karakter ASCII yang bisa dicetak")
	}
	fields, err := readTlv(text)
	if err != nil {
		return fail(err.Error())
	}
	byTag := make(map[string]string, len(fields))
	for _, f := range fields {
		if _, dup := byTag[f.Tag]; dup {
			return fail(fmt.Sprintf("Tag %s muncul lebih dari sekali", f.Tag))
		}
		byTag[f.Tag] = f.Value
	}
	get := func(tag string) (string, bool) { v, ok := byTag[tag]; return v, ok }

	if len(fields) == 0 || fields[len(fields)-1].Tag != "63" {
		return fail("Tag CRC (63) harus ada di akhir payload")
	}
	last := fields[len(fields)-1]
	if !hex4Re.MatchString(last.Value) {
		return fail("Nilai CRC harus 4 digit heksadesimal")
	}
	crc := strings.ToUpper(last.Value)
	expected := Crc16(text[:len(text)-4])
	if crc != expected {
		return fail(fmt.Sprintf("CRC nggak cocok: di payload %s, hasil hitung %s", crc, expected))
	}
	if fields[0].Tag != "00" {
		return fail("Tag 00 (versi format) harus jadi field pertama")
	}
	if byTag["00"] != "01" {
		return fail(`Tag 00 (versi format) harus "01"`)
	}
	initiation, ok := get("01")
	if !ok {
		return fail("Tag 01 (jenis QRIS) nggak ada")
	}
	if initiation != InitStatic && initiation != InitDynamic {
		return fail(fmt.Sprintf(`Tag 01 harus "%s" (statis) atau "%s" (dinamis), dapat "%s"`, InitStatic, InitDynamic, initiation))
	}
	mcc, ok := get("52")
	if !ok {
		return fail("Tag 52 (kode kategori merchant) nggak ada")
	}
	if !mccRe.MatchString(mcc) {
		return fail(fmt.Sprintf(`Tag 52 harus 4 digit angka, dapat "%s"`, mcc))
	}
	currency, ok := get("53")
	if !ok {
		return fail("Tag 53 (mata uang) nggak ada")
	}
	if currency != Currency {
		return fail(fmt.Sprintf(`Tag 53 harus "%s" (Rupiah), dapat "%s"`, Currency, currency))
	}
	country, ok := get("58")
	if !ok {
		return fail("Tag 58 (negara) nggak ada")
	}
	if country != Country {
		return fail(fmt.Sprintf(`Tag 58 harus "%s", dapat "%s"`, Country, country))
	}
	merchantName, ok := get("59")
	if !ok {
		return fail("Tag 59 (nama merchant) nggak ada")
	}
	if len(merchantName) < 1 {
		return fail("Tag 59 (nama merchant) harus 1 sampai 25 karakter")
	}
	if len(merchantName) > 25 {
		if !loose {
			return fail("Tag 59 (nama merchant) harus 1 sampai 25 karakter")
		}
		warnings = append(warnings, fmt.Sprintf("Tag 59 (nama merchant) %d karakter, melebihi batas 25", len(merchantName)))
	}
	merchantCity, ok := get("60")
	if !ok {
		return fail("Tag 60 (kota merchant) nggak ada")
	}
	if len(merchantCity) < 1 {
		return fail("Tag 60 (kota merchant) harus 1 sampai 15 karakter")
	}
	if len(merchantCity) > 15 {
		if !loose {
			return fail("Tag 60 (kota merchant) harus 1 sampai 15 karakter")
		}
		warnings = append(warnings, fmt.Sprintf("Tag 60 (kota merchant) %d karakter, melebihi batas 15", len(merchantCity)))
	}
	amount, hasAmount := get("54")
	if hasAmount && !nominalRe.MatchString(amount) {
		return fail(fmt.Sprintf(`Tag 54 (nominal) nggak valid: "%s"`, amount))
	}
	var fee *FeeParsed
	if tip, ok := get("55"); ok {
		switch tip {
		case "01":
			fee = &FeeParsed{Type: FeePrompt}
		case "02":
			v, has := get("56")
			if !has || !nominalRe.MatchString(v) {
				return fail("Tag 56 (biaya tetap) nggak ada atau nggak valid")
			}
			fee = &FeeParsed{Type: FeeFixed, Amount: v}
		case "03":
			v, has := get("57")
			if !has || !percentTagRe.MatchString(v) {
				return fail("Tag 57 (biaya persen) nggak ada atau nggak valid")
			}
			fee = &FeeParsed{Type: FeePercent, Percent: v}
		default:
			return fail(fmt.Sprintf(`Tag 55 harus "01", "02", atau "03", dapat "%s"`, tip))
		}
	}

	var nmid, criteria string
	acquirers := []Acquirer{}
	templates := 0
	for _, f := range fields {
		n, _ := strconv.Atoi(f.Tag)
		if n < 26 || n > 51 {
			continue
		}
		sub, serr := readTlv(f.Value)
		if serr != nil {
			msg := fmt.Sprintf("Template merchant (tag %s) rusak: %s", f.Tag, serr.Error())
			if !loose {
				return fail(msg)
			}
			warnings = append(warnings, msg)
			templates++
			continue
		}
		rec := toRecord(sub)
		gui, has := rec["00"]
		if !has {
			msg := fmt.Sprintf("Template merchant (tag %s) nggak punya GUI (sub-tag 00)", f.Tag)
			if !loose {
				return fail(msg)
			}
			warnings = append(warnings, msg)
			templates++
			continue
		}
		templates++
		if strings.ToUpper(gui) == GUI {
			nmid = rec["02"]
			criteria = rec["03"]
		} else {
			acquirers = append(acquirers, Acquirer{
				Tag: f.Tag, GUI: gui, PAN: rec["01"], MerchantID: rec["02"], Criteria: rec["03"], Fields: sub,
			})
		}
	}
	if templates == 0 {
		return fail("Template merchant (tag 26 sampai 51) nggak ada")
	}

	var additional Additional
	if extra, ok := get("62"); ok {
		sub, serr := readTlv(extra)
		if serr != nil {
			msg := fmt.Sprintf("Data tambahan (tag 62) rusak: %s", serr.Error())
			if !loose {
				return fail(msg)
			}
			warnings = append(warnings, msg)
		} else {
			rec := toRecord(sub)
			for _, kv := range additionalTags {
				if v, has := rec[kv.tag]; has {
					*additional.ptr(kv.name) = v
				}
			}
		}
	}

	t := Dynamic
	if initiation == InitStatic {
		t = Static
	}
	q := &Qris{
		Type:         t,
		MerchantName: merchantName,
		MerchantCity: merchantCity,
		PostalCode:   byTag["61"],
		MCC:          mcc,
		Currency:     currency,
		Country:      country,
		Amount:       amount,
		Fee:          fee,
		NMID:         nmid,
		Criteria:     criteria,
		Acquirers:    acquirers,
		Additional:   additional,
		Fields:       fields,
		CRC:          crc,
		Warnings:     warnings,
	}
	return q, nil
}

// IsQris mengecek apakah payload QRIS valid.
func IsQris(payload string, opts ...ParseOption) bool {
	_, err := ParseQris(payload, opts...)
	return err == nil
}

// NormalisasiQris membersihkan payload hasil scan atau copy-paste: spasi di awal/akhir, baris baru, tab, NBSP,
// zero-width space, dan BOM dibuang. Spasi di tengah dipertahankan.
func NormalisasiQris(payload string) string { return cleanPayload(payload) }
