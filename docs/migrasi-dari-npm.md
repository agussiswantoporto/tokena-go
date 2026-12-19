# Migrasi dari versi npm

`tokena-go` adalah port Go dari [`tokena`](https://www.npmjs.com/package/tokena). Fiturnya sama. Yang berbeda cuma bentuk API supaya natural di Go.

## Fungsi

| npm | Go |
| --- | --- |
| `validateToken(s)` → `{ valid }` | `ValidateToken(s)` → `error` (`nil` kalau valid) |
| `isValidToken(s)` | `IsValidToken(s)` |
| `validateCustomerId` / `isValidCustomerId` | `ValidateCustomerID` / `IsValidCustomerID` |
| `parseToken(s)` → `{ valid, token, formatted, masked, groups, icon }` | `ParseToken(s)` → `(*Token, error)` |
| `parseTarget(s)` | `ParseTarget(s)` → `(*Target, error)` |
| `detectInputType(s)` | `DetectInputType(s)` (`InputToken`, `InputMeter`, `InputCustomerID`, `InputUnknown`) |
| `formatToken(s, sep)` (throw) | `FormatToken(s, tokena.WithSeparator(sep))` → `(string, error)` |
| `formatTarget(n, "meter", sep)` | `FormatTarget(n, tokena.TargetMeter, tokena.WithSeparator(sep))` |
| `maskToken(s, "x")` | `MaskToken(s, tokena.WithMaskChar("x"))` (tanpa error) |
| `extractTokens(text)` | `ExtractTokens(text)` (`nil` kalau kosong) |
| `extractToken(text)` → `string \| undefined` | `ExtractToken(text)` → `(string, bool)` |
| `generateToken({ format: "formatted" })` | `GenerateToken(tokena.WithFormatted())` |
| `parseTariff(s)` | `ParseTariff(s)` → `(*Tariff, error)` |
| `getTariffClass(code)` → `TariffClass \| undefined` | `GetTariffClass(code)` → `(TariffClass, bool)` |
| `listTariffClasses()` | `ListTariffClasses()` |
| `TARIFF_CLASSES` (objek) | `ListTariffClasses()` atau `GetTariffClass(kode)` |
| `formatPower(va)` | `FormatPower(va)` → `(string, error)` |
| `TOKEN_DENOMINATIONS`, `isStandardDenomination(n)` | `TokenDenominations`, `IsStandardDenomination(n)` |
| `TOKEN_LENGTH`, `METER_LENGTH`, `CUSTOMER_ID_LENGTH`, `PLN_ICON` | `TokenLength`, `MeterLength`, `CustomerIDLength`, `PLNIcon` |

## Hal yang berbeda

- **Logo PLN.** Versi npm mengirim `icons/pln.svg` di dalam paket. Di Go, isinya ter-embed di binary (`tokena.PLNIconSVG`), dan `PLNIcon` berisi path relatifnya.
- **`Tariff.PowerVA`** bertipe `float64` (nilainya bilangan bulat) supaya hasilnya sama dengan versi npm untuk angka yang sangat besar. `0` berarti daya nggak ada di teks.
- **Generator.** `GenerateToken` dan kawan-kawannya memakai `math/rand` dan nggak pernah gagal, jadi nggak mengembalikan `error`.

## Pola umum

| npm (TypeScript) | Go |
| --- | --- |
| `{ valid: true, ... } \| { valid: false, error }` | `(hasil, error)`, `error` berisi pesan Bahasa Indonesia yang sama |
| Objek opsi `{ decimals: 2 }` | Functional options atau struct opsi |
| `number \| string \| bigint` | `Amount` (`any`): string desimal, semua tipe integer, float, `*big.Int` |
| Fungsi yang `throw` | Fungsi yang mengembalikan `error` (tidak ada `panic`) |
| `camelCase` | `PascalCase` (diekspor) |
| Sub-path (`pkg/validate`) | Satu package (atau sub-package kalau disebutkan) |
