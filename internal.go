package idqris

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

var (
	twoDigits     = regexp.MustCompile(`^\d{2}$`)
	printableOnly = regexp.MustCompile(`^[\x20-\x7E]+$`)
	amountRe      = regexp.MustCompile(`^\d+(\.\d{1,2})?$`)
	thousandsRe   = regexp.MustCompile(`^\d{1,3}(\.\d{3})+$`)
	percentRe     = regexp.MustCompile(`^\d{1,2}(\.\d{1,2})?$`)
	leadZerosRe   = regexp.MustCompile(`^0+(\d)`)
	noiseRe       = regexp.MustCompile("[\r\n\t\v\f\u00A0\u200B-\u200D\u2060\uFEFF]")
)

// additionalTags memetakan nama data tambahan ke sub-tag di tag 62 (urutan penting buat parse).
var additionalTags = []struct {
	name string
	tag  string
}{
	{"billNumber", "01"},
	{"mobile", "02"},
	{"storeLabel", "03"},
	{"loyaltyNumber", "04"},
	{"referenceLabel", "05"},
	{"customerLabel", "06"},
	{"terminalLabel", "07"},
	{"purpose", "08"},
}

func (a *Additional) ptr(name string) *string {
	switch name {
	case "billNumber":
		return &a.BillNumber
	case "mobile":
		return &a.Mobile
	case "storeLabel":
		return &a.StoreLabel
	case "loyaltyNumber":
		return &a.LoyaltyNumber
	case "referenceLabel":
		return &a.ReferenceLabel
	case "customerLabel":
		return &a.CustomerLabel
	case "terminalLabel":
		return &a.TerminalLabel
	case "purpose":
		return &a.Purpose
	}
	return nil
}

// jsLen menghitung panjang string dalam satuan UTF-16 (code unit), supaya batas panjang field QRIS konsisten untuk karakter non-ASCII.
func jsLen(s string) int { return len(utf16.Encode([]rune(s))) }

func readTlv(text string) ([]Field, error) {
	var fields []Field
	i := 0
	for i < len(text) {
		if i+4 > len(text) {
			return nil, fmt.Errorf("Data terpotong di posisi %d", i)
		}
		tag := text[i : i+2]
		lenStr := text[i+2 : i+4]
		if !twoDigits.MatchString(tag) {
			return nil, fmt.Errorf("Tag \"%s\" di posisi %d harus 2 digit angka", tag, i)
		}
		if !twoDigits.MatchString(lenStr) {
			return nil, fmt.Errorf("Panjang data tag %s harus 2 digit angka, dapat \"%s\"", tag, lenStr)
		}
		n, _ := strconv.Atoi(lenStr)
		start := i + 4
		end := start + n
		if end > len(text) {
			return nil, fmt.Errorf("Panjang tag %s (%d) melebihi sisa data", tag, n)
		}
		fields = append(fields, Field{Tag: tag, Value: text[start:end]})
		i = end
	}
	return fields, nil
}

func encodeField(f Field) (string, error) {
	if !twoDigits.MatchString(f.Tag) {
		return "", fmt.Errorf("Tag \"%s\" harus 2 digit angka", f.Tag)
	}
	if jsLen(f.Value) > 99 {
		return "", fmt.Errorf("Isi tag %s maksimal 99 karakter", f.Tag)
	}
	return f.Tag + fmt.Sprintf("%02d", jsLen(f.Value)) + f.Value, nil
}

func encodeFields(fields []Field) (string, error) {
	var b strings.Builder
	for _, f := range fields {
		s, err := encodeField(f)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

func buildPayload(fields []Field) (string, error) {
	var body []Field
	for _, f := range fields {
		if f.Tag != "63" {
			body = append(body, f)
		}
	}
	enc, err := encodeFields(body)
	if err != nil {
		return "", err
	}
	head := enc + "6304"
	return head + Crc16(head), nil
}

func setField(fields []Field, tag, value string) []Field {
	idx := -1
	for i, f := range fields {
		if f.Tag == tag {
			idx = i
			break
		}
	}
	cp := append([]Field(nil), fields...)
	if idx >= 0 {
		cp[idx] = Field{Tag: tag, Value: value}
		return cp
	}
	// Sisipkan sebelum tag pertama yang lebih besar (daftar belum tentu terurut, jadi cari linear).
	at := -1
	for i, f := range cp {
		if f.Tag > tag {
			at = i
			break
		}
	}
	if at < 0 {
		at = len(cp)
	}
	cp = append(cp, Field{})
	copy(cp[at+1:], cp[at:])
	cp[at] = Field{Tag: tag, Value: value}
	return cp
}

func removeFields(fields []Field, tags ...string) []Field {
	var out []Field
outer:
	for _, f := range fields {
		for _, t := range tags {
			if f.Tag == t {
				continue outer
			}
		}
		out = append(out, f)
	}
	return out
}

func assertText(label, value string, max int) (string, error) {
	n := jsLen(value)
	if n < 1 || n > max {
		return "", fmt.Errorf("%s harus 1 sampai %d karakter", label, max)
	}
	if !printableOnly.MatchString(value) {
		return "", fmt.Errorf("%s hanya boleh berisi karakter ASCII yang bisa dicetak", label)
	}
	return value, nil
}

// numberText mengubah angka atau string jadi teks desimal. isString true kalau aslinya string.
func numberText(input any, label string, kind string) (string, bool, error) {
	switch v := input.(type) {
	case string:
		return strings.TrimSpace(v), true, nil
	case int:
		return strconv.Itoa(v), false, nil
	case int8, int16, int32, int64:
		return fmt.Sprintf("%d", v), false, nil
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v), false, nil
	case float64:
		if v != v || v > 1.7976931348623157e308 || v < -1.7976931348623157e308 {
			return "", false, fmt.Errorf("%s harus angka yang valid", label)
		}
		return strconv.FormatFloat(v, 'f', -1, 64), false, nil
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32), false, nil
	}
	return "", false, fmt.Errorf("%s harus berupa number atau string angka", kind)
}

func normalizeAmount(input any, label string) (string, error) {
	s, isString, err := numberText(input, label, label)
	if err != nil {
		return "", err
	}
	if strings.Contains(s, ",") {
		return "", fmt.Errorf("%s pakai titik untuk desimal, bukan koma, dan tanpa pemisah ribuan: \"%s\"", label, s)
	}
	if isString && thousandsRe.MatchString(s) {
		return "", fmt.Errorf("%s kelihatannya pakai titik sebagai pemisah ribuan: \"%s\". Tulis tanpa pemisah, misalnya \"%s\"", label, s, strings.ReplaceAll(s, ".", ""))
	}
	if !amountRe.MatchString(s) {
		return "", fmt.Errorf("%s harus angka positif, maksimal 2 desimal, tanpa pemisah ribuan: \"%s\"", label, s)
	}
	s = leadZerosRe.ReplaceAllString(s, "$1")
	if f, _ := strconv.ParseFloat(s, 64); !(f > 0) {
		return "", fmt.Errorf("%s harus lebih dari 0", label)
	}
	if len(s) > 13 {
		return "", fmt.Errorf("%s maksimal 13 karakter", label)
	}
	return s, nil
}

func normalizePercent(input any) (string, error) {
	var s string
	switch v := input.(type) {
	case string:
		s = strings.TrimSpace(v)
	default:
		t, _, err := numberText(input, "Persentase biaya", "Persentase biaya")
		if err != nil {
			return "", err
		}
		s = t
	}
	f, _ := strconv.ParseFloat(s, 64)
	if !percentRe.MatchString(s) || !(f > 0) || !(f < 100) {
		return "", fmt.Errorf("Persentase biaya harus di atas 0 dan di bawah 100, maksimal 2 desimal: \"%s\"", s)
	}
	return leadZerosRe.ReplaceAllString(s, "$1"), nil
}

func feeFields(fee *Fee) ([]Field, error) {
	if fee == nil {
		return nil, errors.New("Biaya (fee) harus berupa objek")
	}
	switch fee.Type {
	case FeePrompt:
		return []Field{{"55", "01"}}, nil
	case FeeFixed:
		a, err := normalizeAmount(fee.Amount, "Biaya tetap")
		if err != nil {
			return nil, err
		}
		return []Field{{"55", "02"}, {"56", a}}, nil
	case FeePercent:
		p, err := normalizePercent(fee.Percent)
		if err != nil {
			return nil, err
		}
		return []Field{{"55", "03"}, {"57", p}}, nil
	}
	return nil, errors.New(`Tipe biaya harus "prompt", "fixed", atau "percent"`)
}

func mergeAdditional(base []Field, add *Additional) ([]Field, error) {
	result := base
	if add == nil {
		return result, nil
	}
	a := *add
	for _, kv := range additionalTags {
		value := *a.ptr(kv.name)
		if value == "" {
			continue
		}
		text, err := assertText("Data tambahan "+kv.name, value, 25)
		if err != nil {
			return nil, err
		}
		result = setField(result, kv.tag, text)
	}
	return result, nil
}

func cleanPayload(text string) string {
	return strings.TrimSpace(noiseRe.ReplaceAllString(text, ""))
}
