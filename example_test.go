package tokena_test

import (
	"fmt"

	tokena "github.com/agussiswantoporto/tokena-go"
)

func ExampleParseToken() {
	tk, _ := tokena.ParseToken("12345678901234567890")
	fmt.Println(tk.Formatted)
	fmt.Println(tk.Masked)
	// Output:
	// 1234-5678-9012-3456-7890
	// 1234-****-****-****-7890
}

func ExampleParseTarget() {
	tg, _ := tokena.ParseTarget("1234 5678 901")
	fmt.Println(tg.Type, tg.Label, tg.Masked)
	_, err := tokena.ParseTarget("123")
	fmt.Println(err)
	// Output:
	// meter Nomor meter 123*****901
	// Panjang nomor tidak valid (nomor meter 11 digit, ID pelanggan 12 digit)
}

func ExampleValidateToken() {
	fmt.Println(tokena.ValidateToken("1234-5678-9012-3456-7890"))
	fmt.Println(tokena.ValidateToken("1111 1111 1111 1111 1111"))
	// Output:
	// <nil>
	// Token listrik tidak valid (angkanya sama semua)
}

func ExampleExtractTokens() {
	fmt.Println(tokena.ExtractTokens("Token: 1234-5678-9012-3456-7890 dan 9876 5432 1098 7654 3210."))
	// Output:
	// [12345678901234567890 98765432109876543210]
}

func ExampleParseTariff() {
	t, _ := tokena.ParseTariff("R1M 900")
	fmt.Println(t.Code, t.RTM, t.PowerLabel, t.Class.Name)
	// Output:
	// R1 true 900 VA Rumah Tangga Kecil
}

func ExampleDetectInputType() {
	fmt.Println(tokena.DetectInputType("12345678901234567890"))
	fmt.Println(tokena.DetectInputType("12345678901"))
	fmt.Println(tokena.DetectInputType("abc"))
	// Output:
	// token
	// meter
	// unknown
}
