package idqris

// Type adalah jenis QRIS: statis atau dinamis.
type Type string

const (
	// Static adalah QRIS statis (tanpa nominal, tag 01 = "11").
	Static Type = "static"
	// Dynamic adalah QRIS dinamis (dengan nominal, tag 01 = "12").
	Dynamic Type = "dynamic"
)

// Konstanta QRIS.
const (
	// GUI adalah identitas global QRIS (sub-tag 00 di template merchant NMID).
	GUI = "ID.CO.QRIS.WWW"
	// Currency adalah kode mata uang Rupiah (ISO 4217 numerik).
	Currency = "360"
	// Country adalah kode negara Indonesia.
	Country = "ID"
	// InitStatic adalah nilai tag 01 untuk QRIS statis.
	InitStatic = "11"
	// InitDynamic adalah nilai tag 01 untuk QRIS dinamis.
	InitDynamic = "12"
)

// Criteria adalah kriteria merchant yang dikenal: UMI, UKE, UME, URE, UBE.
var Criteria = []string{"UMI", "UKE", "UME", "URE", "UBE"}

// Field adalah satu pasangan tag dan nilai (TLV) di payload.
type Field struct {
	Tag   string
	Value string
}

// FeeType adalah jenis biaya layanan (tag 55).
type FeeType string

const (
	// FeePrompt meminta pembeli mengisi biaya sendiri (tag 55 = "01").
	FeePrompt FeeType = "prompt"
	// FeeFixed biaya tetap (tag 55 = "02", nominal di tag 56).
	FeeFixed FeeType = "fixed"
	// FeePercent biaya persen (tag 55 = "03", persen di tag 57).
	FeePercent FeeType = "percent"
)

// Fee adalah biaya layanan buat GenerateQris, JadikanDinamis, dan UbahNominal.
// Amount dipakai buat FeeFixed dan Percent buat FeePercent. Isinya string desimal atau angka (int, float64, dan seterusnya).
type Fee struct {
	Type    FeeType
	Amount  any
	Percent any
}

// FeeParsed adalah biaya layanan hasil ParseQris.
type FeeParsed struct {
	Type    FeeType
	Amount  string
	Percent string
}

// Additional adalah data tambahan (tag 62). String kosong berarti nggak diisi.
type Additional struct {
	BillNumber     string
	Mobile         string
	StoreLabel     string
	LoyaltyNumber  string
	ReferenceLabel string
	CustomerLabel  string
	TerminalLabel  string
	Purpose        string
}

// Acquirer adalah template merchant acquirer (tag 26 sampai 51) hasil ParseQris.
type Acquirer struct {
	Tag        string
	GUI        string
	PAN        string
	MerchantID string
	Criteria   string
	Fields     []Field
}

// Qris adalah hasil ParseQris yang valid.
type Qris struct {
	Type         Type
	MerchantName string
	MerchantCity string
	PostalCode   string
	MCC          string
	Currency     string
	Country      string
	Amount       string
	Fee          *FeeParsed
	NMID         string
	Criteria     string
	Acquirers    []Acquirer
	Additional   Additional
	Fields       []Field
	CRC          string
	// Warnings berisi peringatan, hanya terisi pada mode loose.
	Warnings []string
}

// AcquirerInput adalah acquirer buat GenerateQris. Tag bawaan 26 (boleh 26 sampai 50).
type AcquirerInput struct {
	Tag        int
	GUI        string
	PAN        string
	MerchantID string
	Criteria   string
}

// GenerateOptions adalah opsi GenerateQris.
type GenerateOptions struct {
	MerchantName string
	MerchantCity string
	MCC          string
	Acquirer     *AcquirerInput
	NMID         string
	Criteria     string
	PostalCode   string
	// Type kosong: "dynamic" kalau Amount diisi, selain itu "static".
	Type Type
	// Amount nil artinya nggak ada nominal. Isinya string desimal atau angka.
	Amount     any
	Fee        *Fee
	Additional *Additional
}

// ToDynamicOptions adalah opsi JadikanDinamis.
type ToDynamicOptions struct {
	Amount     any
	Fee        *Fee
	Additional *Additional
}

// UpdateAmountOptions adalah opsi UbahNominal. Amount nil dan Fee nil berarti nggak diubah.
type UpdateAmountOptions struct {
	Amount any
	Fee    *Fee
	// RemoveFee menghapus biaya layanan (setara fee: null di versi npm).
	RemoveFee bool
}

// Merchant adalah ringkasan data merchant hasil AmbilMerchant.
type Merchant struct {
	Name       string
	City       string
	PostalCode string
	MCC        string
	NMID       string
	Criteria   string
}

// UpdateMerchantOptions adalah opsi UbahMerchant. Pointer nil berarti nggak diubah.
type UpdateMerchantOptions struct {
	MerchantName *string
	MerchantCity *string
	PostalCode   *string
	// RemovePostalCode menghapus kode pos (setara postalCode: null di versi npm).
	RemovePostalCode bool
}

// String mengembalikan pointer ke s, buat mengisi field pointer di opsi.
func String(s string) *string { return &s }

type parseConfig struct {
	loose   bool
	badMode bool
}

// ParseOption mengatur ParseQris.
type ParseOption func(*parseConfig)

// WithLoose memakai mode longgar: pelanggaran ringan jadi peringatan di Qris.Warnings, bukan error.
func WithLoose() ParseOption { return func(c *parseConfig) { c.loose = true } }

// WithStrict memakai mode ketat (bawaan).
func WithStrict() ParseOption { return func(c *parseConfig) { c.loose = false } }

// WithMode memilih mode lewat teks: "strict" atau "loose". Selain itu ParseQris mengembalikan error
// (sama seperti opsi mode di versi npm).
func WithMode(mode string) ParseOption {
	return func(c *parseConfig) {
		switch mode {
		case "strict":
			c.loose, c.badMode = false, false
		case "loose":
			c.loose, c.badMode = true, false
		default:
			c.badMode = true
		}
	}
}
