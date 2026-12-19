// Membuat testdata/golden.json dari paket npm `tokena` (acuan perilaku).
// Pakai: cd testdata/gen && npm i && node golden.mjs
import { writeFileSync } from "node:fs";
import * as t from "tokena";

const cases = [];
const run = (fn) => {
  try {
    const v = fn();
    return { out: v === undefined ? null : v };
  } catch (e) {
    return { err: e.message };
  }
};
const add = (fn, args, f) => cases.push({ fn, args, ...run(f) });

const inputs = [
  "", "   ", "abc", "1234", "12345678901", "123456789012", "12345678901234567890", "1234-5678-9012-3456-7890", "1234 5678 9012 3456 7890",
  "1234.5678.9012.3456.7890", "(1234)5678901234567890", "11111111111", "111111111111", "11111111111111111111", "00000000000", "12345678901a",
  "1234\u00A05678\u00A09012\u00A03456\u00A07890", "\uFEFF12345678901\uFEFF", "\u008512345678901", " 12345678901 ", "1234 5678 901", "1234-5678-9012", "1234567890123456789012",
  "12345678901234567890 ", "٠١٢٣٤٥٦٧٨٩٠١", "1 2 3 4 5 6 7 8 9 0 1", "123-456-789-01", "12345678900", "99999999990", "01234567890",
];
for (const s of inputs) {
  for (const fn of ["validateToken", "validateMeterNumber", "validateCustomerId", "validateTarget"]) add(fn, [s], () => t[fn](s));
  for (const fn of ["isValidToken", "isValidMeterNumber", "isValidCustomerId", "isValidTarget"]) add(fn, [s], () => t[fn](s));
  add("parseToken", [s], () => t.parseToken(s));
  add("parseTarget", [s], () => t.parseTarget(s));
  add("detectInputType", [s], () => t.detectInputType(s));
  add("formatToken", [s], () => t.formatToken(s));
  add("formatToken", [s, "."], () => t.formatToken(s, "."));
  add("formatToken", [s, ""], () => t.formatToken(s, ""));
  for (const type of ["meter", "customer-id"]) {
    add("formatTarget", [s, type], () => t.formatTarget(s, type));
    add("formatTarget", [s, type, "-"], () => t.formatTarget(s, type, "-"));
    add("maskTarget", [s, type], () => t.maskTarget(s, type));
    add("maskTarget", [s, type, "#"], () => t.maskTarget(s, type, "#"));
  }
  add("maskToken", [s], () => t.maskToken(s));
  add("maskToken", [s, "x"], () => t.maskToken(s, "x"));
}

const texts = [
  "", "Token: 1234-5678-9012-3456-7890 terima kasih", "1234567890123456 7890", "a 1234 5678 9012 3456 7890 b 1234 5678 9012 3456 7891", "1234567890123456789012", "x12345678901234567890",
  "12345678901234567890y", "11111111111111111111", "1234-5678-9012-3456-7890 dan 1234 5678 9012 3456 7890", "12345678901234567890 12345678901234567891", "no token here",
  "12345 67890 12345 67890", "1234\u00A05678\u00A09012\u00A03456\u00A07890", "1234-5678-9012-3456-78901", "123456789012345678901234567890", "tok\n1234\t5678 9012-3456-7890\n",
  "1234  5678 9012 3456 7890", "1234--5678", "9876 5432 1098 7654 3210, 9876-5432-1098-7654-3210",
];
for (const s of texts) {
  add("extractTokens", [s], () => t.extractTokens(s));
  add("extractToken", [s], () => t.extractToken(s));
}

const tariffs = [
  "R1", "r1", "R-1", "R-1/TR", "R-1/TR 1300VA", "R1M 900", "R1M900", "R1/TR 1.300 VA", "R-1/TR 1.300", "B2 6600 VA", "B-2/TR 6.600", "I3/TM 2,5 kVA", "I-3/TM 1.5 KVA", "I3 200 kVA", "P1 3500",
  "S2", "S-2/TR 2200 VA", "T", "C", "L", "L/TR-TM-TT", "L/TR-TM-TT 100 kVA", "R2 3500VA", "R3 6600VA", "R3M", "RM", "R", "R0", "R9", "X1", "Z", "", "   ", "abc", "R1M 0", "R1 0 VA", "R1 1.3.5 kVA", "R1 1,3,5 kVA",
  "B1 450", "B1/TR 450 VA", "I4/TT 30000 kVA", "R-1 / TR 900 VA", "R1 /TR,900VA", "R 1 900", "R-1/TX", "R1/TR-TM-TT 900", "R1 900 va", "p3 450va", "P3", "R1 12345678901234567890 VA", "R1 0,5 kVA", "R1 0.4 kVA",
  "R1/TM 900", "T 100 kVA", "C 1000", "r-1/tr 1300va",
];
for (const s of tariffs) {
  add("parseTariff", [s], () => t.parseTariff(s));
  add("getTariffClass", [s], () => t.getTariffClass(s) ?? null);
}
add("listTariffClasses", [], () => t.listTariffClasses());
for (const v of [1, 450, 900, 1300, 2200, 3500, 6600, 10000, 1234567, 1300.5, 0.5, 1234.5678, 99999.9999, 0, -1, NaN, Infinity, 200000]) add("formatPower", [v], () => t.formatPower(v));
for (const v of [20000, 50000, 100000, 20001, 0, 50000000, 1e9]) add("isStandardDenomination", [v], () => t.isStandardDenomination(v));
add("TOKEN_DENOMINATIONS", [], () => [...t.TOKEN_DENOMINATIONS]);
add("constants", [], () => ({ TOKEN_LENGTH: t.TOKEN_LENGTH, METER_LENGTH: t.METER_LENGTH, CUSTOMER_ID_LENGTH: t.CUSTOMER_ID_LENGTH, PLN_ICON: t.PLN_ICON }));

writeFileSync(new URL("../golden.json", import.meta.url), JSON.stringify(cases));
console.log(cases.length, "kasus,", cases.filter((c) => c.err).length, "error");
