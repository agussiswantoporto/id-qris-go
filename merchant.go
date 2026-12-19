package idqris

import "errors"

// AmbilMerchant mengambil ringkasan data merchant dari payload. Error kalau payload nggak valid.
func AmbilMerchant(payload string) (*Merchant, error) {
	q, err := ParseQris(payload)
	if err != nil {
		return nil, err
	}
	return &Merchant{
		Name: q.MerchantName, City: q.MerchantCity, PostalCode: q.PostalCode,
		MCC: q.MCC, NMID: q.NMID, Criteria: q.Criteria,
	}, nil
}

// UbahMerchant mengubah nama, kota, atau kode pos merchant lalu menghitung ulang CRC.
func UbahMerchant(payload string, opts UpdateMerchantOptions) (string, error) {
	if opts.MerchantName == nil && opts.MerchantCity == nil && opts.PostalCode == nil && !opts.RemovePostalCode {
		return "", errors.New("Isi minimal salah satu: merchantName, merchantCity, atau postalCode")
	}
	parsed, err := ParseQris(payload)
	if err != nil {
		return "", errors.New("QRIS nggak valid: " + err.Error())
	}
	next := parsed.Fields
	if opts.MerchantName != nil {
		v, err := assertText("Nama merchant", *opts.MerchantName, 25)
		if err != nil {
			return "", err
		}
		next = setField(next, "59", v)
	}
	if opts.MerchantCity != nil {
		v, err := assertText("Kota merchant", *opts.MerchantCity, 15)
		if err != nil {
			return "", err
		}
		next = setField(next, "60", v)
	}
	if opts.RemovePostalCode {
		next = removeFields(next, "61")
	} else if opts.PostalCode != nil {
		v, err := assertText("Kode pos", *opts.PostalCode, 10)
		if err != nil {
			return "", err
		}
		next = setField(next, "61", v)
	}
	return buildPayload(next)
}
