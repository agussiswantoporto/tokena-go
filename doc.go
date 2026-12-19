// Package tokena memvalidasi, mem-parse, memformat, menyamarkan, meng-generate, dan mengekstrak token listrik,
// nomor meter, dan ID pelanggan PLN Indonesia, plus data golongan tarif. Tanpa dependency di luar pustaka
// standar Go.
//
// # Langsung gas
//
//	tokena.IsValidToken("1234-5678-9012-3456-7890") // true
//
//	tk, _ := tokena.ParseToken("12345678901234567890")
//	tk.Formatted // "1234-5678-9012-3456-7890"
//	tk.Masked    // "1234-****-****-****-7890"
//
//	tg, _ := tokena.ParseTarget("1234 5678 901")
//	tg.Type   // tokena.TargetMeter
//	tg.Masked // "123*****901"
//
//	tokena.ExtractTokens("Token: 1234-5678-9012-3456-7890 terima kasih") // ["12345678901234567890"]
//
// # Panjang digit
//
// Token 20 digit ([TokenLength]), nomor meter 11 digit ([MeterLength]), dan ID pelanggan 12 digit
// ([CustomerIDLength]). Spasi, strip, titik, dan kurung dibersihkan otomatis. Nomor yang digitnya sama semua
// ditolak.
//
// # Fungsi
//
//   - [ValidateToken], [ValidateMeterNumber], [ValidateCustomerID], [ValidateTarget]: error nil kalau valid.
//     Versi IsValid* mengembalikan bool.
//   - [ParseToken], [ParseTarget], [DetectInputType]: membongkar input.
//   - [FormatToken], [FormatTarget], [MaskToken], [MaskTarget]: tampilan dan sensor. Opsi: [WithSeparator], [WithMaskChar].
//   - [ExtractTokens], [ExtractToken]: mengambil token dari teks bebas.
//   - [GenerateToken], [GenerateMeterNumber], [GenerateCustomerID]: data dummy buat testing. Opsi: [WithFormatted].
//   - [ParseTariff], [GetTariffClass], [ListTariffClasses], [FormatPower]: golongan tarif PLN.
//   - [TokenDenominations], [IsStandardDenomination]: nominal token yang umum dijual.
//   - [PLNIcon], [PLNIconSVG]: logo PLN.
//
// # Error
//
// Tidak ada fungsi yang panic. Semua mengembalikan error dengan pesan Bahasa Indonesia.
//
// # Dokumentasi lain
//
// Panduan per topik ada di folder docs/ (https://github.com/agussiswantoporto/tokena-go/tree/main/docs):
// panduan.md (cara pakai lengkap), referensi.md (sumber data dan rujukan), dan pengembangan.md (struktur
// proyek dan alur rilis).
package tokena
