package tokena

// TargetType adalah jenis nomor tujuan: nomor meter atau ID pelanggan.
type TargetType string

const (
	// TargetMeter adalah nomor meter (11 digit).
	TargetMeter TargetType = "meter"
	// TargetCustomerID adalah ID pelanggan (12 digit).
	TargetCustomerID TargetType = "customer-id"
)

// InputType adalah hasil DetectInputType.
type InputType string

const (
	// InputMeter adalah nomor meter.
	InputMeter InputType = "meter"
	// InputCustomerID adalah ID pelanggan.
	InputCustomerID InputType = "customer-id"
	// InputToken adalah token listrik.
	InputToken InputType = "token"
	// InputUnknown berarti nggak dikenali.
	InputUnknown InputType = "unknown"
)

// TariffVoltage adalah tegangan golongan tarif.
type TariffVoltage string

const (
	// VoltageTR adalah tegangan rendah.
	VoltageTR TariffVoltage = "TR"
	// VoltageTM adalah tegangan menengah.
	VoltageTM TariffVoltage = "TM"
	// VoltageTT adalah tegangan tinggi.
	VoltageTT TariffVoltage = "TT"
)

// Target adalah hasil ParseTarget (nomor meter atau ID pelanggan yang valid).
type Target struct {
	Type TargetType
	// Number adalah nomor polos, cuma angka.
	Number string
	// Formatted adalah nomor dengan pemisah buat ditampilin, mis. "1234 5678 901".
	Formatted string
	// Masked adalah nomor yang disamarkan, aman buat log/struk, mis. "123*****901".
	Masked string
	Length int
	// Label adalah label manusiawi: "Nomor meter" atau "ID pelanggan".
	Label string
	// Icon adalah path logo PLN relatif ke root modul.
	Icon string
}

// Token adalah hasil ParseToken.
type Token struct {
	// Token adalah token polos 20 digit.
	Token string
	// Formatted adalah token dengan pemisah, mis. "1234-5678-9012-3456-7890".
	Formatted string
	// Masked adalah token yang disamarkan, mis. "1234-****-****-****-7890".
	Masked string
	// Groups adalah lima kelompok 4 digit.
	Groups [5]string
	Icon   string
}

// TariffClass adalah satu golongan tarif PLN.
type TariffClass struct {
	// Code adalah kode ringkas, mis. "R1".
	Code string
	// FullCode adalah kode lengkap, mis. "R-1/TR".
	FullCode string
	Category string
	Name     string
	Voltage  TariffVoltage
	// PowerRange adalah batas daya secara umum. Bisa beda tipis antar wilayah/periode.
	PowerRange string
}

// Tariff adalah hasil ParseTariff.
type Tariff struct {
	// Raw adalah teks asli yang dikasih.
	Raw   string
	Code  string
	Class TariffClass
	// RTM bernilai true kalau kode berakhiran M (mis. R1M = Rumah Tangga Mampu).
	RTM bool
	// PowerVA adalah daya dalam VA (bilangan bulat, disimpan sebagai float64 supaya aman buat angka yang sangat besar),
	// 0 kalau nggak ada di teks.
	PowerVA float64
	// PowerLabel adalah daya yang rapi buat ditampilin, mis. "1.300 VA". Kosong kalau nggak ada daya.
	PowerLabel string
}
