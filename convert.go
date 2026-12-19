package idqris

import (
	"errors"
	"fmt"
)

func mustParse(payload string) ([]Field, error) {
	q, err := ParseQris(payload)
	if err != nil {
		return nil, fmt.Errorf("QRIS nggak valid: %s", err.Error())
	}
	return q.Fields, nil
}

func fieldValue(fields []Field, tag string) (string, bool) {
	for _, f := range fields {
		if f.Tag == tag {
			return f.Value, true
		}
	}
	return "", false
}

// JadikanDinamis mengubah QRIS statis jadi dinamis dengan nominal (dan biaya, data tambahan) yang diberikan.
func JadikanDinamis(payload string, opts ToDynamicOptions) (string, error) {
	fields, err := mustParse(payload)
	if err != nil {
		return "", err
	}
	amount, err := normalizeAmount(opts.Amount, "Nominal")
	if err != nil {
		return "", err
	}
	next := setField(fields, "01", InitDynamic)
	next = setField(next, "54", amount)
	if opts.Fee != nil {
		next = removeFields(next, "55", "56", "57")
		ff, err := feeFields(opts.Fee)
		if err != nil {
			return "", err
		}
		for _, f := range ff {
			next = setField(next, f.Tag, f.Value)
		}
	}
	if opts.Additional != nil {
		var sub []Field
		if existing, ok := fieldValue(next, "62"); ok {
			sub, err = readTlv(existing)
			if err != nil {
				return "", fmt.Errorf("Data tambahan (tag 62) rusak: %s", err.Error())
			}
		}
		merged, err := mergeAdditional(sub, opts.Additional)
		if err != nil {
			return "", err
		}
		if len(merged) > 0 {
			enc, err := encodeFields(merged)
			if err != nil {
				return "", err
			}
			next = setField(next, "62", enc)
		}
	}
	return buildPayload(next)
}

// JadikanStatis mengubah QRIS dinamis jadi statis (nominal dan biaya dibuang).
func JadikanStatis(payload string) (string, error) {
	fields, err := mustParse(payload)
	if err != nil {
		return "", err
	}
	return buildPayload(removeFields(setField(fields, "01", InitStatic), "54", "55", "56", "57"))
}

// UbahNominal mengubah nominal dan/atau biaya pada QRIS dinamis.
func UbahNominal(payload string, opts UpdateAmountOptions) (string, error) {
	if opts.Amount == nil && opts.Fee == nil && !opts.RemoveFee {
		return "", errors.New("Isi minimal salah satu: amount atau fee")
	}
	fields, err := mustParse(payload)
	if err != nil {
		return "", err
	}
	if v, _ := fieldValue(fields, "01"); v != InitDynamic {
		return "", errors.New("QRIS-nya masih statis, pakai jadikanDinamis dulu")
	}
	next := fields
	if opts.Amount != nil {
		a, err := normalizeAmount(opts.Amount, "Nominal")
		if err != nil {
			return "", err
		}
		next = setField(next, "54", a)
	}
	if opts.Fee != nil || opts.RemoveFee {
		next = removeFields(next, "55", "56", "57")
		if opts.Fee != nil {
			ff, err := feeFields(opts.Fee)
			if err != nil {
				return "", err
			}
			for _, f := range ff {
				next = setField(next, f.Tag, f.Value)
			}
		}
	}
	return buildPayload(next)
}
