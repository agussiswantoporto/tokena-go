package tokena

import "regexp"

var tokenPattern = regexp.MustCompile(`(?:\d{4}[` + jsSpaceClass + `\-]?){4}\d{4}`)
var nonDigits = regexp.MustCompile(`\D`)

func isDigitByte(b byte) bool { return b >= '0' && b <= '9' }

// ExtractTokens mengambil semua token listrik (20 digit) dari teks bebas, tanpa duplikat, sesuai urutan kemunculan.
// Token boleh ditulis polos atau dipisah spasi dan strip. Angka yang menempel dengan digit lain (mis. nomor yang
// lebih panjang) dan token yang digitnya sama semua diabaikan. Nggak pernah error: teks tanpa token menghasilkan nil.
func ExtractTokens(text string) []string {
	if text == "" {
		return nil
	}
	var found []string
	for _, loc := range tokenPattern.FindAllStringIndex(text, -1) {
		start, end := loc[0], loc[1]
		if start > 0 && isDigitByte(text[start-1]) {
			continue
		}
		if end < len(text) && isDigitByte(text[end]) {
			continue
		}
		digits := nonDigits.ReplaceAllString(text[start:end], "")
		if isUniformDigits(digits) {
			continue
		}
		dup := false
		for _, f := range found {
			if f == digits {
				dup = true
				break
			}
		}
		if !dup {
			found = append(found, digits)
		}
	}
	return found
}

// ExtractToken mengambil token pertama dari teks. ok bernilai false kalau nggak ada.
func ExtractToken(text string) (token string, ok bool) {
	all := ExtractTokens(text)
	if len(all) == 0 {
		return "", false
	}
	return all[0], true
}
