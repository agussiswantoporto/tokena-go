package tokena

import (
	"math/rand"
	"strings"
)

type generateConfig struct{ formatted bool }

// GenerateOption mengatur GenerateToken, GenerateMeterNumber, dan GenerateCustomerID.
type GenerateOption func(*generateConfig)

// WithFormatted menghasilkan nomor dengan pemisah (bukan digit polos).
func WithFormatted() GenerateOption { return func(c *generateConfig) { c.formatted = true } }

func randomDigits(length int) string {
	for {
		var b strings.Builder
		for i := 0; i < length; i++ {
			b.WriteByte(byte('0' + rand.Intn(10)))
		}
		if s := b.String(); !isUniformDigits(s) {
			return s
		}
	}
}

func newGenerateConfig(opts []GenerateOption) generateConfig {
	var c generateConfig
	for _, o := range opts {
		o(&c)
	}
	return c
}

// GenerateToken membuat token 20 digit acak yang lolos validasi. Cuma buat testing, bukan token PLN asli.
func GenerateToken(opts ...GenerateOption) string {
	digits := randomDigits(TokenLength)
	if newGenerateConfig(opts).formatted {
		f, _ := FormatToken(digits)
		return f
	}
	return digits
}

// GenerateMeterNumber membuat nomor meter 11 digit acak yang lolos validasi.
func GenerateMeterNumber(opts ...GenerateOption) string {
	digits := randomDigits(MeterLength)
	if newGenerateConfig(opts).formatted {
		f, _ := FormatTarget(digits, TargetMeter)
		return f
	}
	return digits
}

// GenerateCustomerID membuat ID pelanggan 12 digit acak yang lolos validasi.
func GenerateCustomerID(opts ...GenerateOption) string {
	digits := randomDigits(CustomerIDLength)
	if newGenerateConfig(opts).formatted {
		f, _ := FormatTarget(digits, TargetCustomerID)
		return f
	}
	return digits
}
