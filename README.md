# tokena-go

> Validator, parser, formatter, generator, dan extractor token listrik, nomor meter, dan ID pelanggan PLN Indonesia, plus data golongan tarif. Tanpa dependency di luar pustaka standar Go.

[![Go Reference](https://pkg.go.dev/badge/github.com/agussiswantoporto/tokena-go.svg)](https://pkg.go.dev/github.com/agussiswantoporto/tokena-go)
![Go version](https://img.shields.io/badge/go-%3E%3D1.21-00ADD8?logo=go)
![license](https://img.shields.io/github/license/agussiswantoporto/tokena-go.svg)
[![Saweria](https://img.shields.io/badge/Saweria-Traktir_Kopi-FAA307?style=flat)](https://saweria.co/agussiswantome)

Diuji dengan 898 kasus uji (`golden_test.go`), termasuk pesan error.

```bash
go get github.com/agussiswantoporto/tokena-go
```

## Langsung gas

```go
import "github.com/agussiswantoporto/tokena-go"

tokena.IsValidToken("1234-5678-9012-3456-7890") // true

tk, err := tokena.ParseToken("12345678901234567890")
// tk.Formatted == "1234-5678-9012-3456-7890", tk.Masked == "1234-****-****-****-7890"

tg, err := tokena.ParseTarget("1234 5678 901")
// tg.Type == tokena.TargetMeter, tg.Masked == "123*****901"

tokena.ExtractTokens("Token: 1234-5678-9012-3456-7890 terima kasih") // ["12345678901234567890"]
```

## Ringkasan API

| Fungsi | Buat apa |
| --- | --- |
| `ValidateToken`, `ValidateMeterNumber`, `ValidateCustomerID`, `ValidateTarget` | Cek format, `nil` kalau valid (versi `IsValid*` mengembalikan `bool`) |
| `ParseToken`, `ParseTarget`, `DetectInputType` | Bongkar input dan tebak jenisnya dari panjang digit |
| `FormatToken`, `FormatTarget` | Tampilan dengan pemisah |
| `MaskToken`, `MaskTarget` | Sensor buat log dan struk |
| `ExtractTokens`, `ExtractToken` | Ambil token dari teks bebas |
| `GenerateToken`, `GenerateMeterNumber`, `GenerateCustomerID` | Data dummy buat testing |
| `ParseTariff`, `GetTariffClass`, `ListTariffClasses`, `FormatPower` | Golongan tarif PLN dan daya |
| `TokenDenominations`, `IsStandardDenomination` | Nominal token yang umum dijual |
| `PLNIcon`, `PLNIconSVG` | Logo PLN (SVG, ter-embed di binary) |

Semua fungsi mengembalikan `error` (bukan panic) dengan pesan Bahasa Indonesia.

Panjang digit: token 20, nomor meter 11, ID pelanggan 12. Pemisah (spasi, strip, titik, kurung) dibersihkan otomatis.

## Dokumentasi

| Dokumen | Isinya |
| --- | --- |
| [Referensi API di pkg.go.dev](https://pkg.go.dev/github.com/agussiswantoporto/tokena-go) | Semua tipe, fungsi, opsi, dan contoh yang bisa dijalankan |
| [Panduan](docs/panduan.md) | Cara pakai lengkap per topik, dengan contoh |
| [Referensi dan sumber data](docs/referensi.md) | Dari mana data, standar, dan aturannya berasal |
| [Pengembangan](docs/pengembangan.md) | Struktur proyek, cara menjalankan test, fixture, dan alur rilis |
| [CHANGELOG](https://github.com/agussiswantoporto/tokena-go/blob/main/CHANGELOG.md) | Riwayat perubahan |

## Referensi

Sumber ilmu dan data yang dipakai. Rincian tambahan (mis. tabel logo dan golongan tarif) ada di [docs/referensi.md](docs/referensi.md).

- [Let's demystify that 20-digit utility token (Part 1)](https://mwangi-patrick.medium.com/lets-demystify-that-20-digit-utility-token-part-1-74c85eebbac4): format token 20 digit dalam 5 kelompok 4 digit.
- [Let's demystify that 20-digit utility token (Part 2)](https://medium.com/codex/lets-demystify-that-20-digit-utility-token-part-2-64ca45f4b88b): isi token (class, subclass, TID, nominal, CRC) yang terenkripsi, jadi nggak bisa diverifikasi dari luar.
- [Cryptorefills: How to use a PLN prepaid electricity token](https://www.cryptorefills.com/en/help/mobile-top-ups/how-to-redeem-pln-electricity): cara input token di meter dan call center PLN 123.
- [EcoFlow: How to check your electricity meter number](https://www.ecoflow.com/za/blog/how-to-check-my-electricity-meter-number): nomor referensi meter STS (11 atau 13 digit).
- [PLN Batam: Penyesuaian Tarif Tenaga Listrik (Okt-Des 2025)](https://www.plnbatam.com/wp-content/uploads/2026/02/TARIF-PLN-BATAM-TW4-2025-Tampilan-Website.pdf): nama dan batas daya golongan tarif (R-1/TR sampai P-3/TR, Layanan Khusus). Tarif Batam bisa beda dari tarif nasional, dipakai hanya buat nama golongan dan gambaran daya.
- [Wikimedia Commons: Logo PLN (cropped).svg](https://commons.wikimedia.org/wiki/File:Logo_PLN_(cropped).svg): sumber file logo di folder `icons/`.
- [Saweria](https://saweria.co/agussiswantome): dukungan buat proyek ini.

## Kompatibilitas

- **Go** 1.21 atau lebih baru.
- **Platform** Linux, macOS, dan Windows (tanpa cgo).
- **Dependency** hanya pustaka standar Go.

## Buat ngoprek

```bash
git clone https://github.com/agussiswantoporto/tokena-go.git
cd tokena-go
go vet ./...
go test ./...
```

Struktur proyek, fixture uji, dan alur rilis ada di [docs/pengembangan.md](docs/pengembangan.md).

## Mau nyumbang?

Boleh banget. Fork, bikin branch, tambahin kode dan test, pastikan `gofmt`, `go vet`, dan `go test ./...` lolos, lalu bikin pull request. Ada ide atau bug? Buka [issue](https://github.com/agussiswantoporto/tokena-go/issues).

## Dukung proyek ini

Library ini gratis dan bebas dipakai. Kalau kebetulan ngebantu, mau traktir kopi lewat [Saweria](https://saweria.co/agussiswantome) juga boleh, makasih banyak. ☕

<p align="center">
  <a href="https://saweria.co/agussiswantome">
    <img src="https://cdn.jsdelivr.net/gh/agussiswantoporto/tokena-go@main/icons/saweria.png" alt="Traktir kopi lewat Saweria" width="360" />
  </a>
</p>

<p align="center">
  <a href="https://saweria.co/agussiswantome"><b>saweria.co/agussiswantome</b></a>
</p>

## Lisensi

[MIT](https://github.com/agussiswantoporto/tokena-go/blob/main/LICENSE) — pakai bebas, gratis.
