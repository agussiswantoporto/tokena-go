# Referensi dan sumber data

Dokumen ini mencatat dari mana ilmu, data, dan standar yang dipakai di `tokena-go` berasal.

- [Let's demystify that 20-digit utility token (Part 1)](https://mwangi-patrick.medium.com/lets-demystify-that-20-digit-utility-token-part-1-74c85eebbac4): format token 20 digit dalam 5 kelompok 4 digit.
- [Let's demystify that 20-digit utility token (Part 2)](https://medium.com/codex/lets-demystify-that-20-digit-utility-token-part-2-64ca45f4b88b): isi token (class, subclass, TID, nominal, CRC) yang terenkripsi, jadi nggak bisa diverifikasi dari luar.
- [Cryptorefills: How to use a PLN prepaid electricity token](https://www.cryptorefills.com/en/help/mobile-top-ups/how-to-redeem-pln-electricity): cara input token di meter dan call center PLN 123.
- [EcoFlow: How to check your electricity meter number](https://www.ecoflow.com/za/blog/how-to-check-my-electricity-meter-number): nomor referensi meter STS (11 atau 13 digit).
- [PLN Batam: Penyesuaian Tarif Tenaga Listrik (Okt-Des 2025)](https://www.plnbatam.com/wp-content/uploads/2026/02/TARIF-PLN-BATAM-TW4-2025-Tampilan-Website.pdf): nama dan batas daya golongan tarif (R-1/TR sampai P-3/TR, Layanan Khusus). Tarif Batam bisa beda dari tarif nasional, dipakai hanya buat nama golongan dan gambaran daya.
- [Wikimedia Commons: Logo PLN (cropped).svg](https://commons.wikimedia.org/wiki/File:Logo_PLN_(cropped).svg): sumber file logo di folder `icons/`.
- [Saweria](https://saweria.co/agussiswantome): dukungan buat proyek ini.

## Golongan Tarif

Daftar golongan yang dikenal `ParseTariff` dan `getTariffClass`:

| Kode | Kode lengkap  | Kategori               | Nama                       | Daya (umumnya)                         |
| ---- | ------------- | ---------------------- | -------------------------- | -------------------------------------- |
| R1   | `R-1/TR`      | Rumah Tangga           | Rumah Tangga Kecil         | 450, 900, 1.300, 2.200 VA              |
| R2   | `R-2/TR`      | Rumah Tangga           | Rumah Tangga Menengah      | di atas 2.200 VA s.d. 5.500 VA         |
| R3   | `R-3/TR`      | Rumah Tangga           | Rumah Tangga Besar         | di atas 5.500 VA                       |
| B1   | `B-1/TR`      | Bisnis                 | Bisnis Kecil               | daya kecil (batas beda antar wilayah)  |
| B2   | `B-2/TR`      | Bisnis                 | Bisnis Menengah            | sampai 200 kVA                         |
| B3   | `B-3/TM`      | Bisnis                 | Bisnis Besar               | di atas 200 kVA                        |
| I1   | `I-1/TR`      | Industri               | Industri Kecil             | 450 VA s.d. 14 kVA                     |
| I2   | `I-2/TR`      | Industri               | Industri Menengah          | di atas 14 kVA s.d. 200 kVA            |
| I3   | `I-3/TM`      | Industri               | Industri Besar             | di atas 200 kVA                        |
| I4   | `I-4/TT`      | Industri               | Industri Skala Besar       | di atas 30.000 kVA                     |
| S1   | `S-1/TR`      | Sosial                 | Sosial Kecil               | daya kecil                             |
| S2   | `S-2/TR`      | Sosial                 | Sosial Menengah            | di atas 2.200 VA s.d. 200 kVA          |
| S3   | `S-3/TM`      | Sosial                 | Sosial Besar               | di atas 200 kVA                        |
| P1   | `P-1/TR`      | Kantor Pemerintah      | Kantor Pemerintah Kecil    | 450 VA s.d. 200 kVA                    |
| P2   | `P-2/TM`      | Kantor Pemerintah      | Kantor Pemerintah Besar    | di atas 200 kVA                        |
| P3   | `P-3/TR`      | Penerangan Jalan Umum  | Penerangan Jalan Umum      | 450 VA ke atas                         |
| T    | `T/TM`        | Traksi                 | Traksi (kereta api)        | sesuai kontrak                         |
| C    | `C/TM`        | Curah                  | Curah (penjualan massal)   | sesuai kontrak                         |
| L    | `L/TR-TM-TT`  | Layanan Khusus         | Layanan Khusus             | sesuai kontrak                         |

Keterangan:

- **TR** = Tegangan Rendah, **TM** = Tegangan Menengah, **TT** = Tegangan Tinggi.
- **RTM** (kode berakhiran `M`, mis. `R1M`) = Rumah Tangga Mampu, yaitu pelanggan 900 VA non-subsidi.
- Batas daya itu **gambaran umum**. Penetapan resmi bisa beda tipis antar wilayah dan periode (misalnya di Batam), jadi library ini **nggak** nolak teks tarif cuma karena dayanya di luar rentang.
- Kode `T`, `C`, dan `L` ada tapi jarang muncul di jualan token.

## Logo PLN

| File             | Versi logo               | Sumber                                                                                   |
| ---------------- | ------------------------ | ---------------------------------------------------------------------------------------- |
| `icons/pln.svg`  | Logo PLN (cropped)       | [Wikimedia Commons: Logo PLN (cropped).svg](https://commons.wikimedia.org/wiki/File:Logo_PLN_(cropped).svg) |

Logo adalah merek dagang PT PLN (Persero) dan dipakai cuma buat mengidentifikasi layanan listrik PLN. Library ini nggak berafiliasi dengan PLN.
