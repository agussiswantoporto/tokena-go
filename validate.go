package tokena

import "errors"

func check(input string, k kind) error {
	_, err := normalize(input, k)
	return err
}

// ValidateToken memeriksa token listrik (20 digit). Nil kalau valid, selain itu error berisi alasannya.
func ValidateToken(token string) error { return check(token, kindToken) }

// IsValidToken mengecek token listrik langsung sebagai bool.
func IsValidToken(token string) bool { return ValidateToken(token) == nil }

// ValidateMeterNumber memeriksa nomor meter (11 digit).
func ValidateMeterNumber(meter string) error { return check(meter, kindMeter) }

// IsValidMeterNumber mengecek nomor meter langsung sebagai bool.
func IsValidMeterNumber(meter string) bool { return ValidateMeterNumber(meter) == nil }

// ValidateCustomerID memeriksa ID pelanggan (12 digit).
func ValidateCustomerID(customerID string) error { return check(customerID, kindCustomerID) }

// IsValidCustomerID mengecek ID pelanggan langsung sebagai bool.
func IsValidCustomerID(customerID string) bool { return ValidateCustomerID(customerID) == nil }

// ValidateTarget memeriksa nomor meter (11 digit) atau ID pelanggan (12 digit), dikenali dari panjangnya.
func ValidateTarget(input string) error {
	if len(jsTrim(input)) == 0 {
		return check(input, kindMeter)
	}
	if _, err := normalize(input, kindMeter); err == nil {
		return nil
	}
	if _, err := normalize(input, kindCustomerID); err == nil {
		return nil
	}
	return errors.New("Nomor meter (11 digit) atau ID pelanggan (12 digit) tidak valid")
}

// IsValidTarget mengecek nomor meter atau ID pelanggan langsung sebagai bool.
func IsValidTarget(input string) bool { return ValidateTarget(input) == nil }
