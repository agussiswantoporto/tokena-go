package tokena

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"
)

// golden.json dibuat oleh testdata/gen/golden.mjs (lihat docs/pengembangan.md). Hasil fungsi harus sama persis
// dengan fixture, termasuk pesan error.

type goldenCase struct {
	Fn   string            `json:"fn"`
	Args []json.RawMessage `json:"args"`
	Out  json.RawMessage   `json:"out"`
	Err  *string           `json:"err"`
}

func argString(c goldenCase, i int) string {
	var s string
	if i < len(c.Args) {
		_ = json.Unmarshal(c.Args[i], &s)
	}
	return s
}

func normalizeJSON(v any) any {
	b, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func classMap(c TariffClass) map[string]any {
	return map[string]any{"code": c.Code, "fullCode": c.FullCode, "category": c.Category, "name": c.Name, "voltage": string(c.Voltage), "powerRange": c.PowerRange}
}

func validity(err error) map[string]any {
	if err != nil {
		return map[string]any{"valid": false, "error": err.Error()}
	}
	return map[string]any{"valid": true}
}

func TestGolden(t *testing.T) {
	data, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []goldenCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		a0 := argString(c, 0)
		var got any
		var gotErr error // buat fungsi yang mengembalikan error
		throws := false
		switch c.Fn {
		case "validateToken":
			got = validity(ValidateToken(a0))
		case "validateMeterNumber":
			got = validity(ValidateMeterNumber(a0))
		case "validateCustomerId":
			got = validity(ValidateCustomerID(a0))
		case "validateTarget":
			got = validity(ValidateTarget(a0))
		case "isValidToken":
			got = IsValidToken(a0)
		case "isValidMeterNumber":
			got = IsValidMeterNumber(a0)
		case "isValidCustomerId":
			got = IsValidCustomerID(a0)
		case "isValidTarget":
			got = IsValidTarget(a0)
		case "parseToken":
			tk, err := ParseToken(a0)
			if err != nil {
				got = map[string]any{"valid": false, "error": err.Error()}
			} else {
				got = map[string]any{"valid": true, "token": tk.Token, "formatted": tk.Formatted, "masked": tk.Masked, "groups": tk.Groups[:], "icon": tk.Icon}
			}
		case "parseTarget":
			tg, err := ParseTarget(a0)
			if err != nil {
				got = map[string]any{"valid": false, "error": err.Error()}
			} else {
				got = map[string]any{"valid": true, "type": string(tg.Type), "number": tg.Number, "formatted": tg.Formatted, "masked": tg.Masked, "length": tg.Length, "label": tg.Label, "icon": tg.Icon}
			}
		case "detectInputType":
			got = string(DetectInputType(a0))
		case "formatToken":
			throws = true
			var opts []Option
			if len(c.Args) > 1 {
				opts = append(opts, WithSeparator(argString(c, 1)))
			}
			got, gotErr = FormatToken(a0, opts...)
		case "formatTarget":
			throws = true
			var opts []Option
			if len(c.Args) > 2 {
				opts = append(opts, WithSeparator(argString(c, 2)))
			}
			got, gotErr = FormatTarget(a0, TargetType(argString(c, 1)), opts...)
		case "maskToken":
			var opts []Option
			if len(c.Args) > 1 {
				opts = append(opts, WithMaskChar(argString(c, 1)))
			}
			got = MaskToken(a0, opts...)
		case "maskTarget":
			var opts []Option
			if len(c.Args) > 2 {
				opts = append(opts, WithMaskChar(argString(c, 2)))
			}
			got = MaskTarget(a0, TargetType(argString(c, 1)), opts...)
		case "extractTokens":
			r := ExtractTokens(a0)
			if r == nil {
				r = []string{}
			}
			got = r
		case "extractToken":
			if tk, ok := ExtractToken(a0); ok {
				got = tk
			} else {
				got = nil
			}
		case "parseTariff":
			tf, err := ParseTariff(a0)
			if err != nil {
				got = map[string]any{"valid": false, "error": err.Error()}
			} else {
				m := map[string]any{"valid": true, "raw": tf.Raw, "code": tf.Code, "class": classMap(tf.Class), "rtm": tf.RTM}
				if tf.PowerVA != 0 {
					m["powerVA"] = tf.PowerVA
					m["powerLabel"] = tf.PowerLabel
				}
				got = m
			}
		case "getTariffClass":
			if cl, ok := GetTariffClass(a0); ok {
				got = classMap(cl)
			} else {
				got = nil
			}
		case "listTariffClasses":
			var l []any
			for _, cl := range ListTariffClasses() {
				l = append(l, classMap(cl))
			}
			got = l
		case "formatPower":
			throws = true
			f := math.NaN()
			if string(c.Args[0]) != "null" {
				_ = json.Unmarshal(c.Args[0], &f)
			}
			got, gotErr = FormatPower(f)
		case "isStandardDenomination":
			var f float64
			_ = json.Unmarshal(c.Args[0], &f)
			got = f == math.Trunc(f) && IsStandardDenomination(int64(f))
		case "TOKEN_DENOMINATIONS":
			got = TokenDenominations
		case "constants":
			got = map[string]any{"TOKEN_LENGTH": TokenLength, "METER_LENGTH": MeterLength, "CUSTOMER_ID_LENGTH": CustomerIDLength, "PLN_ICON": PLNIcon}
		default:
			t.Fatalf("fungsi tidak dikenal: %s", c.Fn)
		}
		if throws {
			switch {
			case c.Err == nil && gotErr != nil:
				t.Errorf("%s(%s): error tak terduga: %v", c.Fn, c.Args, gotErr)
			case c.Err != nil && gotErr == nil:
				t.Errorf("%s(%s): seharusnya error %q", c.Fn, c.Args, *c.Err)
			case c.Err != nil && gotErr.Error() != *c.Err:
				t.Errorf("%s(%s): pesan error %q, mau %q", c.Fn, c.Args, gotErr.Error(), *c.Err)
			}
			if c.Err != nil || gotErr != nil {
				continue
			}
		}
		var want any
		_ = json.Unmarshal(c.Out, &want)
		if g := normalizeJSON(got); !reflect.DeepEqual(g, want) {
			t.Errorf("%s(%s):\n dapat %v\n mau   %v", c.Fn, c.Args, g, want)
		}
	}
	t.Logf("%d kasus dibandingkan", len(cases))
}
