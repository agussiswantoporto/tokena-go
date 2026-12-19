package tokena

import "fmt"

// ParseToken membongkar token listrik. Error kalau nggak valid.
func ParseToken(input string) (*Token, error) {
	digits, err := normalize(input, kindToken)
	if err != nil {
		return nil, err
	}
	g := group(digits, tokenGroups)
	var groups [5]string
	copy(groups[:], g)
	formatted, _ := FormatToken(digits)
	return &Token{
		Token:     digits,
		Formatted: formatted,
		Masked:    MaskToken(digits),
		Groups:    groups,
		Icon:      PLNIcon,
	}, nil
}

// ParseTarget membongkar nomor meter (11 digit) atau ID pelanggan (12 digit), dikenali dari panjangnya.
// Error kalau nggak valid.
func ParseTarget(input string) (*Target, error) {
	if digits, err := normalize(input, kindMeter); err == nil {
		f, _ := FormatTarget(digits, TargetMeter)
		return &Target{Type: TargetMeter, Number: digits, Formatted: f, Masked: MaskTarget(digits, TargetMeter),
			Length: MeterLength, Label: labels[kindMeter], Icon: PLNIcon}, nil
	} else if len(jsTrim(input)) == 0 {
		return nil, err
	}
	if digits, err := normalize(input, kindCustomerID); err == nil {
		f, _ := FormatTarget(digits, TargetCustomerID)
		return &Target{Type: TargetCustomerID, Number: digits, Formatted: f, Masked: MaskTarget(digits, TargetCustomerID),
			Length: CustomerIDLength, Label: labels[kindCustomerID], Icon: PLNIcon}, nil
	}
	digits := stripSeparators(jsTrim(input))
	if !digitsOnly.MatchString(digits) {
		return nil, fmt.Errorf("Nomor meter / ID pelanggan hanya boleh berisi angka")
	}
	return nil, fmt.Errorf("Panjang nomor tidak valid (nomor meter %d digit, ID pelanggan %d digit)", MeterLength, CustomerIDLength)
}

// DetectInputType menebak jenis input dari panjang digitnya: token (20), nomor meter (11), ID pelanggan (12),
// atau InputUnknown.
func DetectInputType(input string) InputType {
	if _, err := normalize(input, kindToken); err == nil {
		return InputToken
	}
	if _, err := normalize(input, kindMeter); err == nil {
		return InputMeter
	}
	if _, err := normalize(input, kindCustomerID); err == nil {
		return InputCustomerID
	}
	return InputUnknown
}
