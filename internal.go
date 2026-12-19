package tokena

import (
	"fmt"
	"regexp"
	"strings"
)

// jsSpace adalah himpunan spasi putih Unicode (termasuk NBSP dan BOM) yang dibersihkan dari input.
const jsSpace = "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

// jsSpaceClass adalah isi kelas karakter regexp buat spasi putih Unicode yang sama (\s di regexp Go cuma ASCII).
const jsSpaceClass = `\t\n\v\f\r \x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}`

func jsTrim(s string) string { return strings.Trim(s, jsSpace) }

type kind string

const (
	kindToken      kind = "token"
	kindMeter      kind = "meter"
	kindCustomerID kind = "customer-id"
)

var labels = map[kind]string{
	kindToken:      "Token listrik",
	kindMeter:      "Nomor meter",
	kindCustomerID: "ID pelanggan",
}

var lengths = map[kind]int{
	kindToken:      TokenLength,
	kindMeter:      MeterLength,
	kindCustomerID: CustomerIDLength,
}

var (
	separatorRe = regexp.MustCompile(`[` + jsSpaceClass + `\-.()]`)
	digitsOnly  = regexp.MustCompile(`^\d+$`)
)

func stripSeparators(input string) string { return separatorRe.ReplaceAllString(input, "") }

func isUniformDigits(digits string) bool {
	if digits == "" {
		return false
	}
	for i := 1; i < len(digits); i++ {
		if digits[i] != digits[0] {
			return false
		}
	}
	return digits[0] >= '0' && digits[0] <= '9'
}

// normalize membersihkan pemisah lalu memeriksa panjang dan isi. Error berisi pesan Bahasa Indonesia.
func normalize(input string, k kind) (string, error) {
	label := labels[k]
	trimmed := jsTrim(input)
	if len(trimmed) == 0 {
		return "", fmt.Errorf("%s tidak boleh kosong", label)
	}
	digits := stripSeparators(trimmed)
	if !digitsOnly.MatchString(digits) {
		return "", fmt.Errorf("%s hanya boleh berisi angka", label)
	}
	length := lengths[k]
	if len(digits) != length {
		return "", fmt.Errorf("Panjang %s tidak valid (harus %d digit)", strings.ToLower(label), length)
	}
	if isUniformDigits(digits) {
		return "", fmt.Errorf("%s tidak valid (angkanya sama semua)", label)
	}
	return digits, nil
}

func group(digits string, sizes []int) []string {
	out := make([]string, 0, len(sizes))
	i := 0
	for _, size := range sizes {
		end := i + size
		if end > len(digits) {
			end = len(digits)
		}
		if i > len(digits) {
			i = len(digits)
		}
		out = append(out, digits[i:end])
		i += size
	}
	return out
}
