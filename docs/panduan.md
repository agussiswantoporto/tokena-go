# Panduan tokena-go

Panduan per topik. Daftar lengkap tipe dan fungsi ada di [pkg.go.dev](https://pkg.go.dev/github.com/agussiswantoporto/tokena-go).

## Daftar isi

- [Install](#install)
- [Jenis nomor](#jenis-nomor)
- [Validasi](#validasi)
- [Membongkar input](#membongkar-input)
- [Format dan sensor](#format-dan-sensor)
- [Mengambil token dari teks](#mengambil-token-dari-teks)
- [Data dummy](#data-dummy)
- [Golongan tarif](#golongan-tarif)
- [Nominal token](#nominal-token)
- [Logo PLN](#logo-pln)
- [Penanganan error](#penanganan-error)
- [Contoh: form isi token di aplikasi PPOB](#contoh-form-isi-token-di-aplikasi-ppob)
- [Referensi](#referensi)
- [Tanya jawab](#tanya-jawab)

## Install

```bash
go get github.com/agussiswantoporto/tokena-go
```

Butuh Go 1.21 atau lebih baru. Tidak ada dependency di luar pustaka standar.

```go
import tokena "github.com/agussiswantoporto/tokena-go"
```

## Jenis nomor

| Jenis | Panjang | Contoh tampilan |
| --- | --- | --- |
| Token listrik prabayar | 20 digit | `1234-5678-9012-3456-7890` |
| Nomor meter | 11 digit | `1234 5678 901` |
| ID pelanggan (pascabayar) | 12 digit | `1234 5678 9012` |

Input boleh memakai spasi, strip, titik, atau kurung sebagai pemisah. Semuanya dibersihkan sebelum dicek. Nomor yang digitnya sama semua (`1111 1111 111`) ditolak.

## Validasi

```go
tokena.ValidateToken("1234-5678-9012-3456-7890") // nil
tokena.ValidateToken("1234")                      // error: Panjang token listrik tidak valid (harus 20 digit)
tokena.ValidateToken("1111 1111 1111 1111 1111")  // error: Token listrik tidak valid (angkanya sama semua)

tokena.IsValidMeterNumber("1234 5678 901") // true
tokena.IsValidCustomerID("123456789012")   // true
tokena.IsValidTarget("1234 5678 901")      // true (nomor meter atau ID pelanggan)
```

`ValidateTarget` dan `IsValidTarget` menerima nomor meter (11 digit) atau ID pelanggan (12 digit), dikenali dari panjangnya.

## Membongkar input

```go
tk, err := tokena.ParseToken("12345678901234567890")
tk.Token     // "12345678901234567890"
tk.Formatted // "1234-5678-9012-3456-7890"
tk.Masked    // "1234-****-****-****-7890"
tk.Groups    // [5]string{"1234", "5678", "9012", "3456", "7890"}

tg, err := tokena.ParseTarget("1234 5678 901")
tg.Type      // tokena.TargetMeter (atau tokena.TargetCustomerID)
tg.Number    // "12345678901"
tg.Formatted // "1234 5678 901"
tg.Masked    // "123*****901"
tg.Label     // "Nomor meter"

tokena.DetectInputType("12345678901234567890") // tokena.InputToken
tokena.DetectInputType("12345678901")          // tokena.InputMeter
tokena.DetectInputType("abc")                  // tokena.InputUnknown
```

## Format dan sensor

```go
tokena.FormatToken("12345678901234567890")                          // "1234-5678-9012-3456-7890"
tokena.FormatToken("12345678901234567890", tokena.WithSeparator(" ")) // "1234 5678 9012 3456 7890"
tokena.FormatTarget("12345678901", tokena.TargetMeter)              // "1234 5678 901" (4-4-3)
tokena.FormatTarget("123456789012", tokena.TargetCustomerID)        // "1234 5678 9012" (4-4-4)

tokena.MaskToken("12345678901234567890")                  // "1234-****-****-****-7890"
tokena.MaskTarget("12345678901", tokena.TargetMeter)       // "123*****901"
tokena.MaskToken("12345678901234567890", tokena.WithMaskChar("x")) // "1234-xxxx-xxxx-xxxx-7890"
```

`FormatToken` dan `FormatTarget` mengembalikan `error` kalau nomornya nggak valid. `MaskToken` dan `MaskTarget` nggak pernah error: kalau nomornya nggak valid, hasilnya cuma penyamar (`****`), jadi aman dipakai di log tanpa mengecek lebih dulu.

## Mengambil token dari teks

```go
tokena.ExtractTokens("Token: 1234-5678-9012-3456-7890 dan 9876 5432 1098 7654 3210.")
// []string{"12345678901234567890", "98765432109876543210"}

tk, ok := tokena.ExtractToken("Token Anda 1234 5678 9012 3456 7890")
```

- Token boleh polos atau dipisah spasi dan strip.
- Angka yang menempel dengan digit lain (mis. nomor yang lebih panjang) diabaikan.
- Token yang digitnya sama semua diabaikan.
- Hasil tanpa duplikat, sesuai urutan kemunculan. Teks tanpa token menghasilkan `nil`.

## Data dummy

```go
tokena.GenerateToken()                       // "48203917560284719352"
tokena.GenerateToken(tokena.WithFormatted()) // "4820-3917-5602-8471-9352"
tokena.GenerateMeterNumber()
tokena.GenerateCustomerID(tokena.WithFormatted())
```

Hasilnya selalu lolos validasi, tetapi cuma buat testing atau seeding, bukan token PLN asli. Generator memakai `math/rand`, jadi jangan dipakai buat keperluan keamanan.

## Golongan tarif

```go
t, err := tokena.ParseTariff("R-1/TR 1.300 VA")
t.Code       // "R1"
t.Class.Name // "Rumah Tangga Kecil"
t.Class.Voltage // tokena.VoltageTR
t.PowerVA    // 1300
t.PowerLabel // "1.300 VA"
t.RTM        // false

t2, _ := tokena.ParseTariff("R1M 900") // t2.RTM == true (Rumah Tangga Mampu)
t3, _ := tokena.ParseTariff("I3/TM 2,5 kVA") // t3.PowerVA == 2500

cls, ok := tokena.GetTariffClass("r-1") // kode dibersihkan: huruf besar, tanpa spasi dan strip
all := tokena.ListTariffClasses()       // 19 golongan, urutan tetap
label, err := tokena.FormatPower(1300)  // "1.300 VA"
```

Format yang terbaca: `R1`, `R-1`, `R-1/TR`, `R1M`, `B2 6600 VA`, `I3/TM 2,5 kVA`, dan sejenisnya. Daya boleh ditulis dalam VA atau kVA. Batas daya di `Class.PowerRange` bersifat umum dan bisa beda tipis antar wilayah atau periode.

## Nominal token

```go
tokena.TokenDenominations              // []int64{20000, 50000, 100000, ...}
tokena.IsStandardDenomination(100000)  // true
tokena.IsStandardDenomination(25000)   // false
```

## Logo PLN

`tokena.PLNIconSVG` berisi file `icons/pln.svg` yang ter-embed di binary, siap dikirim lewat HTTP atau disisipkan ke template:

```go
http.HandleFunc("/pln.svg", func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Write(tokena.PLNIconSVG)
})
```

`tokena.PLNIcon` adalah path relatifnya (`icons/pln.svg`) dan dikembalikan di field `Icon` hasil parse. Logo PLN adalah merek dagang pemiliknya dan dipakai hanya buat mengidentifikasi layanan.

## Penanganan error

Tidak ada fungsi yang `panic`. Semua mengembalikan `error` dengan pesan Bahasa Indonesia:

```go
if err := tokena.ValidateMeterNumber(input); err != nil {
	fmt.Println(err) // Nomor meter hanya boleh berisi angka
}
```

## Contoh: form isi token di aplikasi PPOB

```go
func handleCek(w http.ResponseWriter, r *http.Request) {
	target, err := tokena.ParseTarget(r.FormValue("nomor"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Simpan target.Number, tampilkan target.Formatted, dan catat target.Masked di log.
	log.Printf("cek %s %s", target.Label, target.Masked)
	fmt.Fprintf(w, "%s: %s", target.Label, target.Formatted)
}
```

## Referensi

Sumber ilmu dan data yang dipakai ada di [referensi](referensi.md).

## Tanya jawab

**Apakah paket ini mengecek token ke PLN?**
Tidak. Paket ini hanya mengecek bentuk (panjang, isi angka, bukan angka yang sama semua). Keabsahan token dan nomor meter hanya bisa dipastikan lewat PLN atau penyedia pembayaran.

**Kenapa nomor yang digitnya sama semua ditolak?**
Nomor seperti `11111111111` hampir pasti salah ketik atau data dummy, jadi ditolak supaya form lebih bersih.

**Apakah generator aman buat keperluan keamanan?**
Tidak. Generator memakai `math/rand` dan hasilnya hanya buat testing atau seeding, bukan token PLN asli.

**Kenapa `Tariff.PowerVA` bertipe `float64`?**
Nilainya bilangan bulat, tetapi `float64` aman buat angka yang sangat besar tanpa error konversi. `0` berarti daya nggak ada di teks.
