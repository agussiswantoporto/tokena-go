# Changelog
Semua perubahan penting pada proyek ini didokumentasikan di file ini.
Format mengikuti [Keep a Changelog](https://keepachangelog.com/id/1.1.0/)
dan proyek ini menganut [Semantic Versioning](https://semver.org/lang/id/).
## [1.0.1] - 2026-12-19
### Ditambahkan
- `docs/referensi.md` dan bagian Referensi di README: sumber ilmu, data, dan standar yang dipakai, termasuk tabel
  sumber logo dan golongan tarif (kalau relevan).
## [1.0.0] - 2026-12-19
### Ditambahkan
- Rilis pertama:
  validasi (`ValidateToken`, `ValidateMeterNumber`, `ValidateCustomerID`, `ValidateTarget` beserta `IsValid*`),
  `ParseToken`, `ParseTarget`, `DetectInputType`, `FormatToken`, `FormatTarget`, `MaskToken`, `MaskTarget`,
  `ExtractTokens`, `ExtractToken`, `GenerateToken`, `GenerateMeterNumber`, `GenerateCustomerID`.
- Data golongan tarif PLN: `ParseTariff`, `GetTariffClass`, `ListTariffClasses`, `FormatPower`.
- `TokenDenominations` dan `IsStandardDenomination`.
- Logo PLN ter-embed di binary (`PLNIconSVG`) beserta path `PLNIcon`.
- Pola Go: semua fungsi mengembalikan `error` dengan pesan Bahasa Indonesia.
- Test golden (898 kasus) buat menjaga perilaku tetap konsisten.
- Dokumentasi terpisah: `README.md`, `doc.go` (pkg.go.dev), dan folder `docs/` (panduan dan pengembangan).
