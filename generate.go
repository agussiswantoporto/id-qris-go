package idqris

import (
	"errors"
	"regexp"
	"strconv"
)

var mccOnly = regexp.MustCompile(`^\d{4}$`)

// GenerateQris membuat payload QRIS statis atau dinamis lengkap dengan CRC16.
// Error kalau opsi nggak valid (pesan Bahasa Indonesia sama dengan versi npm).
func GenerateQris(o GenerateOptions) (string, error) {
	var amount string
	hasAmount := o.Amount != nil
	if hasAmount {
		a, err := normalizeAmount(o.Amount, "Nominal")
		if err != nil {
			return "", err
		}
		amount = a
	}
	t := o.Type
	if t == "" {
		if hasAmount {
			t = Dynamic
		} else {
			t = Static
		}
	}
	if t != Static && t != Dynamic {
		return "", errors.New(`Jenis QRIS harus "static" atau "dynamic"`)
	}
	if t == Static && (hasAmount || o.Fee != nil) {
		return "", errors.New(`QRIS statis nggak boleh punya nominal atau biaya, pakai type "dynamic"`)
	}
	if t == Dynamic && !hasAmount {
		return "", errors.New("QRIS dinamis wajib punya nominal")
	}
	merchantName, err := assertText("Nama merchant", o.MerchantName, 25)
	if err != nil {
		return "", err
	}
	merchantCity, err := assertText("Kota merchant", o.MerchantCity, 15)
	if err != nil {
		return "", err
	}
	if !mccOnly.MatchString(o.MCC) {
		return "", errors.New("MCC harus 4 digit angka")
	}
	postalCode := ""
	if o.PostalCode != "" {
		postalCode, err = assertText("Kode pos", o.PostalCode, 10)
		if err != nil {
			return "", err
		}
	}

	init := InitDynamic
	if t == Static {
		init = InitStatic
	}
	fields := []Field{{"00", "01"}, {"01", init}}
	if o.Acquirer == nil && o.NMID == "" {
		return "", errors.New("Isi minimal salah satu: acquirer atau nmid")
	}
	if a := o.Acquirer; a != nil {
		tag := a.Tag
		if tag == 0 {
			tag = 26
		}
		if tag < 26 || tag > 50 {
			return "", errors.New("Tag acquirer harus bilangan bulat 26 sampai 50")
		}
		gui, err := assertText("GUI acquirer", a.GUI, 32)
		if err != nil {
			return "", err
		}
		sub := []Field{{"00", gui}}
		if a.PAN != "" {
			v, err := assertText("Merchant PAN", a.PAN, 32)
			if err != nil {
				return "", err
			}
			sub = append(sub, Field{"01", v})
		}
		if a.MerchantID != "" {
			v, err := assertText("Merchant ID", a.MerchantID, 32)
			if err != nil {
				return "", err
			}
			sub = append(sub, Field{"02", v})
		}
		if a.Criteria != "" {
			v, err := assertText("Kriteria merchant", a.Criteria, 8)
			if err != nil {
				return "", err
			}
			sub = append(sub, Field{"03", v})
		}
		enc, err := encodeFields(sub)
		if err != nil {
			return "", err
		}
		fields = append(fields, Field{strconv.Itoa(tag), enc})
	}
	if o.NMID != "" {
		nmid, err := assertText("NMID", o.NMID, 32)
		if err != nil {
			return "", err
		}
		sub := []Field{{"00", GUI}, {"02", nmid}}
		if o.Criteria != "" {
			v, err := assertText("Kriteria merchant", o.Criteria, 8)
			if err != nil {
				return "", err
			}
			sub = append(sub, Field{"03", v})
		}
		enc, err := encodeFields(sub)
		if err != nil {
			return "", err
		}
		fields = append(fields, Field{"51", enc})
	} else if o.Criteria != "" {
		return "", errors.New("Kriteria di level atas butuh nmid. Untuk acquirer, isi acquirer.criteria")
	}
	fields = append(fields, Field{"52", o.MCC}, Field{"53", Currency})
	if hasAmount {
		fields = append(fields, Field{"54", amount})
	}
	if o.Fee != nil {
		ff, err := feeFields(o.Fee)
		if err != nil {
			return "", err
		}
		fields = append(fields, ff...)
	}
	fields = append(fields, Field{"58", Country}, Field{"59", merchantName}, Field{"60", merchantCity})
	if postalCode != "" {
		fields = append(fields, Field{"61", postalCode})
	}
	if o.Additional != nil {
		sub, err := mergeAdditional(nil, o.Additional)
		if err != nil {
			return "", err
		}
		if len(sub) > 0 {
			enc, err := encodeFields(sub)
			if err != nil {
				return "", err
			}
			fields = append(fields, Field{"62", enc})
		}
	}
	return buildPayload(fields)
}
