package tokena

import _ "embed"

// Panjang digit.
const (
	// TokenLength adalah panjang token listrik prabayar (digit).
	TokenLength = 20
	// MeterLength adalah panjang nomor meter (digit).
	MeterLength = 11
	// CustomerIDLength adalah panjang ID pelanggan pascabayar (digit).
	CustomerIDLength = 12
)

// PLNIcon adalah path logo PLN relatif ke root modul. Isi filenya ada di PLNIconSVG.
const PLNIcon = "icons/pln.svg"

// PLNIconSVG berisi logo PLN (SVG) yang di-embed ke dalam binary.
//
//go:embed icons/pln.svg
var PLNIconSVG []byte
