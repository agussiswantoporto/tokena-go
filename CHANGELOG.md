# Changelog
Semua perubahan penting pada proyek ini didokumentasikan di file ini.
Format mengikuti [Keep a Changelog](https://keepachangelog.com/id/1.1.0/)
dan proyek ini menganut [Semantic Versioning](https://semver.org/lang/id/).
## [1.0.0] - 2026-12-19
### Ditambahkan
- Port Go dari paket npm [tokena](https://www.npmjs.com/package/tokena) 1.0.3 dengan perilaku yang sama:
  validasi (`ValidateToken`, `ValidateMeterNumber`, `ValidateCustomerID`, `ValidateTarget` beserta `IsValid*`),
  `ParseToken`, `ParseTarget`, `DetectInputType`, `FormatToken`, `FormatTarget`, `MaskToken`, `MaskTarget`,
  `ExtractTokens`, `ExtractToken`, `GenerateToken`, `GenerateMeterNumber`, `GenerateCustomerID`.
- Data golongan tarif PLN: `ParseTariff`, `GetTariffClass`, `ListTariffClasses`, `FormatPower`.
- `TokenDenominations` dan `IsStandardDenomination`.
- Logo PLN ter-embed di binary (`PLNIconSVG`) beserta path `PLNIcon`.
- Pola Go: semua fungsi mengembalikan `error` dengan pesan Bahasa Indonesia yang sama dengan versi npm.
- Test golden (898 kasus) dari paket npm, buat memastikan hasilnya sama persis.
- Dokumentasi terpisah: `README.md`, `doc.go` (pkg.go.dev), dan folder `docs/`.
