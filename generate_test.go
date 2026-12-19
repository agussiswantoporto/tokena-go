package tokena

import "testing"

func TestGenerateLolosValidasi(t *testing.T) {
	for i := 0; i < 500; i++ {
		if tk := GenerateToken(); len(tk) != TokenLength || !IsValidToken(tk) {
			t.Fatalf("token tidak valid: %q", tk)
		}
		if tk := GenerateToken(WithFormatted()); !IsValidToken(tk) || len(tk) != 24 {
			t.Fatalf("token terformat tidak valid: %q", tk)
		}
		if m := GenerateMeterNumber(); len(m) != MeterLength || !IsValidMeterNumber(m) || DetectInputType(m) != InputMeter {
			t.Fatalf("nomor meter tidak valid: %q", m)
		}
		if m := GenerateMeterNumber(WithFormatted()); !IsValidMeterNumber(m) || len(m) != 13 {
			t.Fatalf("nomor meter terformat tidak valid: %q", m)
		}
		if c := GenerateCustomerID(); len(c) != CustomerIDLength || !IsValidCustomerID(c) || DetectInputType(c) != InputCustomerID {
			t.Fatalf("ID pelanggan tidak valid: %q", c)
		}
		if c := GenerateCustomerID(WithFormatted()); !IsValidCustomerID(c) || len(c) != 14 {
			t.Fatalf("ID pelanggan terformat tidak valid: %q", c)
		}
	}
}

func TestIkonDiEmbed(t *testing.T) {
	if len(PLNIconSVG) == 0 || string(PLNIconSVG[:4]) != "<svg" && string(PLNIconSVG[:5]) != "<?xml" {
		t.Fatalf("ikon PLN tidak ter-embed dengan benar: %q", PLNIconSVG[:min(20, len(PLNIconSVG))])
	}
}
