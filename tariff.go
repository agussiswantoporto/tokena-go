package tokena

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

func tc(code, fullCode, category, name string, v TariffVoltage, power string) TariffClass {
	return TariffClass{Code: code, FullCode: fullCode, Category: category, Name: name, Voltage: v, PowerRange: power}
}

var tariffList = []TariffClass{
	tc("R1", "R-1/TR", "Rumah Tangga", "Rumah Tangga Kecil", VoltageTR, "450 VA, 900 VA, 1.300 VA, 2.200 VA"),
	tc("R2", "R-2/TR", "Rumah Tangga", "Rumah Tangga Menengah", VoltageTR, "di atas 2.200 VA s.d. 5.500 VA"),
	tc("R3", "R-3/TR", "Rumah Tangga", "Rumah Tangga Besar", VoltageTR, "di atas 5.500 VA"),
	tc("B1", "B-1/TR", "Bisnis", "Bisnis Kecil", VoltageTR, "daya kecil (batasnya beda antar wilayah)"),
	tc("B2", "B-2/TR", "Bisnis", "Bisnis Menengah", VoltageTR, "sampai 200 kVA"),
	tc("B3", "B-3/TM", "Bisnis", "Bisnis Besar", VoltageTM, "di atas 200 kVA"),
	tc("I1", "I-1/TR", "Industri", "Industri Kecil", VoltageTR, "450 VA s.d. 14 kVA"),
	tc("I2", "I-2/TR", "Industri", "Industri Menengah", VoltageTR, "di atas 14 kVA s.d. 200 kVA"),
	tc("I3", "I-3/TM", "Industri", "Industri Besar", VoltageTM, "di atas 200 kVA"),
	tc("I4", "I-4/TT", "Industri", "Industri Skala Besar", VoltageTT, "di atas 30.000 kVA"),
	tc("S1", "S-1/TR", "Sosial", "Sosial Kecil", VoltageTR, "daya kecil"),
	tc("S2", "S-2/TR", "Sosial", "Sosial Menengah", VoltageTR, "di atas 2.200 VA s.d. 200 kVA"),
	tc("S3", "S-3/TM", "Sosial", "Sosial Besar", VoltageTM, "di atas 200 kVA"),
	tc("P1", "P-1/TR", "Kantor Pemerintah", "Kantor Pemerintah Kecil", VoltageTR, "450 VA s.d. 200 kVA"),
	tc("P2", "P-2/TM", "Kantor Pemerintah", "Kantor Pemerintah Besar", VoltageTM, "di atas 200 kVA"),
	tc("P3", "P-3/TR", "Penerangan Jalan Umum", "Penerangan Jalan Umum", VoltageTR, "450 VA ke atas"),
	tc("T", "T/TM", "Traksi", "Traksi (kereta api)", VoltageTM, "sesuai kontrak"),
	tc("C", "C/TM", "Curah", "Curah (penjualan massal)", VoltageTM, "sesuai kontrak"),
	tc("L", "L/TR-TM-TT", "Layanan Khusus", "Layanan Khusus", VoltageTR, "sesuai kontrak"),
}

var tariffByCode = func() map[string]TariffClass {
	m := make(map[string]TariffClass, len(tariffList))
	for _, c := range tariffList {
		m[c.Code] = c
	}
	return m
}()

// ListTariffClasses mengembalikan semua golongan tarif (salinan, urutan sama dengan versi npm).
func ListTariffClasses() []TariffClass { return append([]TariffClass(nil), tariffList...) }

var tariffKeyStrip = regexp.MustCompile(`[` + jsSpaceClass + `\-]`)

// GetTariffClass mencari golongan tarif dari kodenya ("R1", "r-1", "B 2"). ok false kalau nggak dikenal.
func GetTariffClass(code string) (TariffClass, bool) {
	key := tariffKeyStrip.ReplaceAllString(strings.ToUpper(jsTrim(code)), "")
	c, ok := tariffByCode[key]
	return c, ok
}

// FormatPower memformat daya: 1300 jadi "1.300 VA". Error kalau daya nggak positif.
func FormatPower(va float64) (string, error) {
	if math.IsNaN(va) || math.IsInf(va, 0) || va <= 0 {
		return "", errors.New("Daya harus berupa angka positif")
	}
	// Seperti Intl.NumberFormat("id-ID"): titik ribuan, koma desimal, maksimal 3 desimal (setengah ke atas
	// dari representasi desimal terpendek).
	s := strconv.FormatFloat(va, 'f', -1, 64)
	intPart, frac, _ := strings.Cut(s, ".")
	if len(frac) > 3 {
		roundUp := frac[3] >= '5'
		frac = frac[:3]
		if roundUp {
			digits := []byte(intPart + frac)
			i := len(digits) - 1
			for ; i >= 0; i-- {
				if digits[i] == '9' {
					digits[i] = '0'
					continue
				}
				digits[i]++
				break
			}
			all := string(digits)
			if i < 0 {
				all = "1" + all
			}
			intPart, frac = all[:len(all)-3], all[len(all)-3:]
		}
	}
	frac = strings.TrimRight(frac, "0")
	var b strings.Builder
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	out := b.String()
	if frac != "" {
		out += "," + frac
	}
	return out + " VA", nil
}

var tariffPattern = regexp.MustCompile(`^([RBISPTCL])[` + jsSpaceClass + `]*-?[` + jsSpaceClass + `]*(\d)?[` + jsSpaceClass + `]*(M)?(?:[` + jsSpaceClass + `]*/[` + jsSpaceClass + `]*(TR|TM|TT)(?:-(?:TM|TT))*)?(?:[` + jsSpaceClass + `/,]+)?(\d+(?:[.,]\d+)*)?[` + jsSpaceClass + `]*(KVA|VA)?$`)

var floatPrefix = regexp.MustCompile(`^[+-]?(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?`)

// jsParseFloat meniru Number.parseFloat: membaca awalan angka dan mengabaikan sisanya.
func jsParseFloat(s string) (float64, bool) {
	m := floatPrefix.FindString(jsTrim(s))
	if m == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(m, 64)
	if err != nil && !math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func parsePower(rawNumber, unit string) (float64, bool) {
	var value float64
	if unit == "KVA" {
		f, ok := jsParseFloat(strings.Replace(rawNumber, ",", ".", 1))
		if !ok {
			return 0, false
		}
		value = f * 1000
	} else {
		digits := strings.NewReplacer(".", "", ",", "").Replace(rawNumber)
		// Number.parseInt: awalan digit saja
		end := 0
		for end < len(digits) && digits[end] >= '0' && digits[end] <= '9' {
			end++
		}
		if end == 0 {
			return 0, false
		}
		f, _ := strconv.ParseFloat(digits[:end], 64)
		value = f
	}
	if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return 0, false
	}
	return math.Floor(value + 0.5), true
}

// ParseTariff membaca kode tarif PLN: "R1", "R-1/TR 1300VA", "R1M 900", "B2 6600 VA", "I3/TM 2,5 kVA".
// Error kalau formatnya atau golongannya nggak dikenal.
func ParseTariff(input string) (*Tariff, error) {
	raw := jsTrim(input)
	if len(raw) == 0 {
		return nil, errors.New("Tarif tidak boleh kosong")
	}
	m := tariffPattern.FindStringSubmatch(strings.ToUpper(raw))
	if m == nil {
		return nil, fmt.Errorf("Format tarif tidak dikenal: %s", raw)
	}
	letter, digit, rtmFlag, rawPower, unit := m[1], m[2], m[3], m[5], m[6]
	code := letter + digit
	cls, ok := tariffByCode[code]
	if !ok {
		return nil, fmt.Errorf("Golongan tarif tidak dikenal: %s", code)
	}
	if rtmFlag != "" && digit == "" {
		return nil, fmt.Errorf("Format tarif tidak dikenal: %s", raw)
	}
	t := &Tariff{Raw: raw, Code: code, Class: cls, RTM: rtmFlag == "M"}
	if rawPower != "" {
		if p, ok := parsePower(rawPower, unit); ok {
			t.PowerVA = p
			t.PowerLabel, _ = FormatPower(p)
		}
	}
	return t, nil
}
