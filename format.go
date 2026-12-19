package tokena

import "strings"

var targetGroups = map[TargetType][]int{
	TargetMeter:      {4, 4, 3},
	TargetCustomerID: {4, 4, 4},
}

var kindOf = map[TargetType]kind{
	TargetMeter:      kindMeter,
	TargetCustomerID: kindCustomerID,
}

var tokenGroups = []int{4, 4, 4, 4, 4}

type formatConfig struct {
	separator string
	maskChar  string
}

// Option mengatur FormatToken, FormatTarget, MaskToken, dan MaskTarget.
type Option func(*formatConfig)

// WithSeparator mengganti pemisah antar kelompok (bawaan "-" buat token, " " buat nomor tujuan).
func WithSeparator(sep string) Option { return func(c *formatConfig) { c.separator = sep } }

// WithMaskChar mengganti karakter penyamar (bawaan "*").
func WithMaskChar(ch string) Option { return func(c *formatConfig) { c.maskChar = ch } }

func newConfig(sep string, opts []Option) formatConfig {
	c := formatConfig{separator: sep, maskChar: "*"}
	for _, o := range opts {
		o(&c)
	}
	return c
}

// FormatToken memformat token jadi lima kelompok 4 digit: "1234-5678-9012-3456-7890".
// Error kalau tokennya nggak valid.
func FormatToken(token string, opts ...Option) (string, error) {
	c := newConfig("-", opts)
	digits, err := normalize(token, kindToken)
	if err != nil {
		return "", err
	}
	return strings.Join(group(digits, tokenGroups), c.separator), nil
}

// FormatTarget memformat nomor meter (4-4-3) atau ID pelanggan (4-4-4). Error kalau nomornya nggak valid.
func FormatTarget(number string, t TargetType, opts ...Option) (string, error) {
	c := newConfig(" ", opts)
	digits, err := normalize(number, kindOf[t])
	if err != nil {
		return "", err
	}
	return strings.Join(group(digits, targetGroups[t]), c.separator), nil
}

// MaskToken menyamarkan token buat log dan struk: "1234-****-****-****-7890".
// Kalau tokennya nggak valid, hasilnya cuma penyamar ("****"). Nggak pernah error.
func MaskToken(token string, opts ...Option) string {
	c := newConfig("-", opts)
	digits, err := normalize(token, kindToken)
	if err != nil {
		return strings.Repeat(c.maskChar, 4)
	}
	g := group(digits, tokenGroups)
	hidden := strings.Repeat(c.maskChar, 4)
	return strings.Join([]string{g[0], hidden, hidden, hidden, g[4]}, "-")
}

// MaskTarget menyamarkan nomor meter atau ID pelanggan: "123*****901".
// Kalau nomornya nggak valid, hasilnya cuma penyamar ("****"). Nggak pernah error.
func MaskTarget(number string, t TargetType, opts ...Option) string {
	c := newConfig(" ", opts)
	digits, err := normalize(number, kindOf[t])
	if err != nil {
		return strings.Repeat(c.maskChar, 4)
	}
	return digits[:3] + strings.Repeat(c.maskChar, len(digits)-6) + digits[len(digits)-3:]
}
