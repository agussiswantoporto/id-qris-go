package idqris

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

// golden.json dibuat oleh testdata/gen/golden.mjs (lihat docs/pengembangan.md). Hasil fungsi harus sama persis
// dengan fixture, termasuk pesan error.

type goldenCase struct {
	Fn   string            `json:"fn"`
	Args []json.RawMessage `json:"args"`
	Opts json.RawMessage   `json:"opts"`
	Out  json.RawMessage   `json:"out"`
	Err  *string           `json:"err"`
}

func raw(m map[string]json.RawMessage, k string) (json.RawMessage, bool) {
	r, ok := m[k]
	return r, ok
}

func str(m map[string]json.RawMessage, k string) string {
	var s string
	if r, ok := m[k]; ok {
		_ = json.Unmarshal(r, &s)
	}
	return s
}

func anyVal(m map[string]json.RawMessage, k string) any {
	r, ok := m[k]
	if !ok || string(r) == "null" {
		return nil
	}
	var v any
	_ = json.Unmarshal(r, &v)
	return v
}

func decodeObj(r json.RawMessage) map[string]json.RawMessage {
	var m map[string]json.RawMessage
	_ = json.Unmarshal(r, &m)
	return m
}

func decodeFee(r json.RawMessage) *Fee {
	m := decodeObj(r)
	return &Fee{Type: FeeType(str(m, "type")), Amount: anyVal(m, "amount"), Percent: anyVal(m, "percent")}
}

func decodeAdditional(r json.RawMessage) *Additional {
	m := decodeObj(r)
	return &Additional{
		BillNumber: str(m, "billNumber"), Mobile: str(m, "mobile"), StoreLabel: str(m, "storeLabel"),
		LoyaltyNumber: str(m, "loyaltyNumber"), ReferenceLabel: str(m, "referenceLabel"),
		CustomerLabel: str(m, "customerLabel"), TerminalLabel: str(m, "terminalLabel"), Purpose: str(m, "purpose"),
	}
}

func decodeGenerate(r json.RawMessage) GenerateOptions {
	m := decodeObj(r)
	o := GenerateOptions{
		MerchantName: str(m, "merchantName"), MerchantCity: str(m, "merchantCity"), MCC: str(m, "mcc"),
		NMID: str(m, "nmid"), Criteria: str(m, "criteria"), PostalCode: str(m, "postalCode"),
		Type: Type(str(m, "type")), Amount: anyVal(m, "amount"),
	}
	if a, ok := raw(m, "acquirer"); ok {
		am := decodeObj(a)
		in := &AcquirerInput{GUI: str(am, "gui"), PAN: str(am, "pan"), MerchantID: str(am, "merchantId"), Criteria: str(am, "criteria")}
		if t, ok := raw(am, "tag"); ok {
			_ = json.Unmarshal(t, &in.Tag)
		}
		o.Acquirer = in
	}
	if f, ok := raw(m, "fee"); ok {
		o.Fee = decodeFee(f)
	}
	if a, ok := raw(m, "additional"); ok {
		o.Additional = decodeAdditional(a)
	}
	return o
}

func fieldsToAny(fs []Field) []any {
	out := []any{}
	for _, f := range fs {
		out = append(out, map[string]any{"tag": f.Tag, "value": f.Value})
	}
	return out
}

// toMap membentuk peta hasil buat dibandingkan dengan fixture (field opsional hanya ada kalau terisi).
func toMap(q *Qris) map[string]any {
	m := map[string]any{
		"valid": true, "type": string(q.Type), "merchantName": q.MerchantName, "merchantCity": q.MerchantCity,
		"mcc": q.MCC, "currency": q.Currency, "country": q.Country, "fields": fieldsToAny(q.Fields), "crc": q.CRC,
		"warnings": stringsToAny(q.Warnings),
	}
	set := func(k, v string) {
		if v != "" {
			m[k] = v
		}
	}
	set("postalCode", q.PostalCode)
	set("amount", q.Amount)
	set("nmid", q.NMID)
	set("criteria", q.Criteria)
	if q.Fee != nil {
		f := map[string]any{"type": string(q.Fee.Type)}
		if q.Fee.Type == FeeFixed {
			f["amount"] = q.Fee.Amount
		}
		if q.Fee.Type == FeePercent {
			f["percent"] = q.Fee.Percent
		}
		m["fee"] = f
	}
	acqs := []any{}
	for _, a := range q.Acquirers {
		am := map[string]any{"tag": a.Tag, "gui": a.GUI, "fields": fieldsToAny(a.Fields)}
		if a.PAN != "" {
			am["pan"] = a.PAN
		}
		if a.MerchantID != "" {
			am["merchantId"] = a.MerchantID
		}
		if a.Criteria != "" {
			am["criteria"] = a.Criteria
		}
		acqs = append(acqs, am)
	}
	m["acquirers"] = acqs
	add := map[string]any{}
	for _, kv := range additionalTags {
		a := q.Additional
		if v := *a.ptr(kv.name); v != "" {
			add[kv.name] = v
		}
	}
	m["additional"] = add
	return m
}

func stringsToAny(s []string) []any {
	out := []any{}
	for _, v := range s {
		out = append(out, v)
	}
	return out
}

func normalize(v any) any {
	b, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func TestGolden(t *testing.T) {
	data, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []goldenCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	checkErr := func(c goldenCase, got error) bool {
		desc := fmt.Sprintf("%s(%s)", c.Fn, string(c.Args[0]))
		switch {
		case c.Err == nil && got != nil:
			t.Errorf("%s: error tak terduga: %v", desc, got)
		case c.Err != nil && got == nil:
			t.Errorf("%s: seharusnya error %q", desc, *c.Err)
		case c.Err != nil && got.Error() != *c.Err:
			t.Errorf("%s: pesan error %q, mau %q", desc, got.Error(), *c.Err)
		}
		return c.Err != nil || got != nil
	}
	compareString := func(c goldenCase, got string, err error) {
		if checkErr(c, err) {
			return
		}
		var want string
		_ = json.Unmarshal(c.Out, &want)
		if got != want {
			t.Errorf("%s(%s, %s): dapat %q, mau %q", c.Fn, c.Args[0], c.Opts, got, want)
		}
	}
	for _, c := range cases {
		var a0 string
		if c.Fn != "generateQris" {
			_ = json.Unmarshal(c.Args[0], &a0)
		}
		switch c.Fn {
		case "crc16":
			var want string
			_ = json.Unmarshal(c.Out, &want)
			if got := Crc16(a0); got != want {
				t.Errorf("crc16(%q): dapat %s, mau %s", a0, got, want)
			}
		case "generateQris":
			got, err := GenerateQris(decodeGenerate(c.Args[0]))
			compareString(c, got, err)
		case "parseQris":
			var opts []ParseOption
			if string(c.Opts) != "null" && len(c.Opts) > 0 {
				om := decodeObj(c.Opts)
				opts = append(opts, WithMode(str(om, "mode")))
			}
			q, err := ParseQris(a0, opts...)
			if checkErr(c, err) {
				continue
			}
			var want any
			_ = json.Unmarshal(c.Out, &want)
			if got := normalize(toMap(q)); !reflect.DeepEqual(got, want) {
				t.Errorf("parseQris(%q, %s):\n dapat %v\n mau   %v", a0, c.Opts, got, want)
			}
		case "isQris":
			var want bool
			_ = json.Unmarshal(c.Out, &want)
			if got := IsQris(a0); got != want {
				t.Errorf("isQris(%q): dapat %v, mau %v", a0, got, want)
			}
		case "normalisasiQris":
			var want string
			_ = json.Unmarshal(c.Out, &want)
			if got := NormalisasiQris(a0); got != want {
				t.Errorf("normalisasiQris(%q): dapat %q, mau %q", a0, got, want)
			}
		case "jadikanDinamis":
			om := decodeObj(c.Args[1])
			o := ToDynamicOptions{Amount: anyVal(om, "amount")}
			if f, ok := raw(om, "fee"); ok {
				o.Fee = decodeFee(f)
			}
			if a, ok := raw(om, "additional"); ok {
				o.Additional = decodeAdditional(a)
			}
			got, err := JadikanDinamis(a0, o)
			compareString(c, got, err)
		case "jadikanStatis":
			got, err := JadikanStatis(a0)
			compareString(c, got, err)
		case "ubahNominal":
			om := decodeObj(c.Args[1])
			o := UpdateAmountOptions{Amount: anyVal(om, "amount")}
			if f, ok := raw(om, "fee"); ok {
				if string(f) == "null" {
					o.RemoveFee = true
				} else {
					o.Fee = decodeFee(f)
				}
			}
			got, err := UbahNominal(a0, o)
			compareString(c, got, err)
		case "ubahMerchant":
			om := decodeObj(c.Args[1])
			var o UpdateMerchantOptions
			if _, ok := raw(om, "merchantName"); ok {
				o.MerchantName = String(str(om, "merchantName"))
			}
			if _, ok := raw(om, "merchantCity"); ok {
				o.MerchantCity = String(str(om, "merchantCity"))
			}
			if p, ok := raw(om, "postalCode"); ok {
				if string(p) == "null" {
					o.RemovePostalCode = true
				} else {
					o.PostalCode = String(str(om, "postalCode"))
				}
			}
			got, err := UbahMerchant(a0, o)
			compareString(c, got, err)
		case "ambilMerchant":
			m, err := AmbilMerchant(a0)
			if string(c.Out) == "null" {
				if err == nil {
					t.Errorf("ambilMerchant(%q): seharusnya gagal", a0)
				}
				continue
			}
			if err != nil {
				t.Errorf("ambilMerchant(%q): %v", a0, err)
				continue
			}
			got := map[string]any{"name": m.Name, "city": m.City, "mcc": m.MCC}
			for k, v := range map[string]string{"postalCode": m.PostalCode, "nmid": m.NMID, "criteria": m.Criteria} {
				if v != "" {
					got[k] = v
				}
			}
			var want any
			_ = json.Unmarshal(c.Out, &want)
			if !reflect.DeepEqual(normalize(got), want) {
				t.Errorf("ambilMerchant(%q): dapat %v, mau %v", a0, got, want)
			}
		default:
			t.Fatalf("fungsi tidak dikenal: %s", c.Fn)
		}
	}
	t.Logf("%d kasus dibandingkan", len(cases))
}
