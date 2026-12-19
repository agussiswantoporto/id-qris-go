// Membuat testdata/golden.json dari paket npm `id-qris` (acuan perilaku).
// Pakai: cd testdata/gen && npm i && node golden.mjs
import { writeFileSync } from "node:fs";
import * as q from "id-qris";

const cases = [];
const run = (fn) => {
  try {
    return { out: fn() };
  } catch (e) {
    return { err: e.message };
  }
};

// ---- crc16
for (const s of ["", "123456789", "00020101021126", "abc", "Rp 1.000", "000201010211520400005303360540510000"]) {
  cases.push({ fn: "crc16", args: [s], out: q.crc16(s) });
}

// ---- generateQris
const acq = { gui: "COM.EXAMPLE.WWW", merchantId: "M12345", pan: "9360001234567890" };
const base = { merchantName: "Toko Maju", merchantCity: "Bandung", mcc: "5812", acquirer: acq };
const gen = [
  base,
  { ...base, acquirer: undefined, nmid: "ID1234567890123" },
  { ...base, nmid: "ID1234567890123", criteria: "UMI" },
  { ...base, acquirer: { ...acq, criteria: "UKE", tag: 30 } },
  { ...base, amount: 10000 },
  { ...base, amount: "12500.50" },
  { ...base, amount: 10000, type: "dynamic", fee: { type: "prompt" } },
  { ...base, amount: 10000, fee: { type: "fixed", amount: 2500 } },
  { ...base, amount: 10000, fee: { type: "fixed", amount: "2500.5" } },
  { ...base, amount: 10000, fee: { type: "percent", percent: 0.7 } },
  { ...base, amount: 10000, fee: { type: "percent", percent: "5" } },
  { ...base, postalCode: "40123" },
  { ...base, additional: { billNumber: "INV001", purpose: "Bayar" } },
  { ...base, amount: 5000, additional: { mobile: "08123456789", storeLabel: "Kasir1", loyaltyNumber: "L1", referenceLabel: "R1", customerLabel: "C1", terminalLabel: "T1" } },
  { ...base, additional: {} },
  // error
  { ...base, type: "static", amount: 1000 },
  { ...base, type: "dynamic" },
  { ...base, type: "weird" },
  { ...base, merchantName: "" },
  { ...base, merchantName: "A".repeat(26) },
  { ...base, merchantName: "Café" },
  { ...base, merchantCity: "B".repeat(16) },
  { ...base, mcc: "58" },
  { ...base, mcc: "58a2" },
  { ...base, acquirer: undefined },
  { ...base, acquirer: { ...acq, tag: 25 } },
  { ...base, acquirer: { ...acq, tag: 51 } },
  { ...base, acquirer: { ...acq, gui: "" } },
  { ...base, acquirer: undefined, nmid: "N", criteria: "TOOLONGCRIT" },
  { ...base, criteria: "UMI" },
  { ...base, amount: "1.000" },
  { ...base, amount: "1,5" },
  { ...base, amount: "abc" },
  { ...base, amount: 0 },
  { ...base, amount: -5 },
  { ...base, amount: "1.234" },
  { ...base, amount: "12345678901234" },
  { ...base, amount: 10000, fee: { type: "percent", percent: 100 } },
  { ...base, amount: 10000, fee: { type: "percent", percent: 0 } },
  { ...base, amount: 10000, fee: { type: "percent", percent: "1.234" } },
  { ...base, amount: 10000, fee: { type: "fixed", amount: 0 } },
  { ...base, amount: 10000, fee: { type: "other" } },
  { ...base, additional: { billNumber: "x".repeat(26) } },
  { ...base, additional: { purpose: "tab\t" } },
  { ...base, postalCode: "P".repeat(11) },
];
const payloads = [];
for (const o of gen) {
  const r = run(() => q.generateQris(o));
  cases.push({ fn: "generateQris", args: [JSON.parse(JSON.stringify(o))], ...r });
  if (r.out) payloads.push(r.out);
}

// ---- parseQris
const statics = payloads.filter((p) => p.slice(10, 12) === "11");
const dynamics = payloads.filter((p) => p.slice(10, 12) === "12");
const mutate = (p) => {
  const out = [];
  out.push(p.slice(0, -4) + "0000"); // CRC salah
  out.push(p.slice(0, -4)); // tanpa CRC
  out.push(p.slice(0, 20)); // terpotong
  out.push(" \n" + p + "\t "); // noise
  out.push(p.toLowerCase());
  out.push(p.replace("5802ID", "5802US"));
  out.push(p.replace("5303360", "5303840"));
  out.push(p.replace("010211", "010213").replace("010212", "010213"));
  out.push(p.replace(/^000201/, "000202"));
  out.push("0102" + p.slice(4)); // urutan salah
  return out;
};
const fix = (s) => {
  // hitung ulang CRC supaya mutasi isi tetap lolos cek CRC
  if (s.length < 8 || !s.endsWith("") ) return s;
  const head = s.slice(0, -4);
  return head + q.crc16(head);
};
const parseInputs = new Set(["", "   ", "abc", "00", "0002", "000201", "0002010102116304ABCD", "Café", "000201010211" + "9".repeat(10)]);
for (const p of [...statics.slice(0, 4), ...dynamics.slice(0, 6), ...payloads.slice(12, 16)]) {
  parseInputs.add(p);
  for (const m of mutate(p)) { parseInputs.add(m); parseInputs.add(fix(m)); }
}
// payload dengan nama merchant melebihi batas, template rusak, dan tag ganda (CRC dihitung ulang)
const withCrc = (body) => body + "6304" + q.crc16(body + "6304");
const tl = (tag, v) => tag + String(v.length).padStart(2, "0") + v;
const head = tl("00", "01") + tl("01", "11");
const tmplOk = tl("26", tl("00", "COM.X") + tl("02", "M1"));
const tail = tl("52", "5812") + tl("53", "360") + tl("58", "ID");
parseInputs.add(withCrc(head + tmplOk + tail + tl("59", "N".repeat(30)) + tl("60", "Bandung")));
parseInputs.add(withCrc(head + tmplOk + tail + tl("59", "Toko") + tl("60", "K".repeat(20))));
parseInputs.add(withCrc(head + tl("26", "zz") + tail + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(head + tl("26", tl("01", "x")) + tail + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(head + tail + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(head + tmplOk + tail + tl("59", "Toko") + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(head + tmplOk + tail + tl("59", "Toko") + tl("60", "Bandung") + tl("62", "zz")));
parseInputs.add(withCrc(head + tmplOk + tail + tl("59", "Toko") + tl("60", "Bandung") + tl("62", tl("01", "B1") + tl("05", "Ref"))));
parseInputs.add(withCrc(head + tmplOk + tail + tl("54", "10.999") + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(head + tmplOk + tail + tl("55", "09") + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(head + tmplOk + tail + tl("55", "02") + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(head + tmplOk + tail + tl("55", "03") + tl("57", "abc") + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(head + tmplOk + tl("52", "58") + tl("53", "360") + tl("58", "ID") + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(tl("00", "02") + tl("01", "11") + tmplOk + tail + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(tl("01", "11") + tl("00", "01") + tmplOk + tail + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(tl("00", "01") + tmplOk + tail + tl("59", "Toko") + tl("60", "Bandung")));
parseInputs.add(withCrc(head + tl("26", tl("00", "id.co.qris.www") + tl("02", "NM1") + tl("03", "UMI")) + tail + tl("59", "Toko") + tl("60", "Bandung")));
for (const s of parseInputs) {
  for (const mode of [undefined, "strict", "loose", "bogus"]) {
    const opts = mode === undefined ? undefined : { mode };
    const r = q.parseQris(s, opts);
    cases.push({ fn: "parseQris", args: [s], opts: opts ?? null, ...(r.valid ? { out: r } : { err: r.error }) });
  }
}
for (const s of [...parseInputs].slice(0, 40)) cases.push({ fn: "isQris", args: [s], out: q.isQris(s) });

// ---- normalisasiQris
for (const s of ["  abc  ", "a\nb\tc", "\uFEFFxyz\u200B", "a b c", "\u00A0x\u00A0", ""]) cases.push({ fn: "normalisasiQris", args: [s], out: q.normalisasiQris(s) });

// ---- konversi dan merchant
for (const p of statics.slice(0, 5)) {
  for (const o of [
    { amount: 10000 }, { amount: "2500.75" }, { amount: 10000, fee: { type: "prompt" } }, { amount: 10000, fee: { type: "fixed", amount: 500 } },
    { amount: 10000, fee: { type: "percent", percent: "2.5" } }, { amount: 10000, additional: { billNumber: "B1", purpose: "P" } },
    { amount: 0 }, { amount: "1.000" }, { amount: 10000, fee: { type: "x" } }, { amount: 10000, additional: { billNumber: "x".repeat(30) } }, {},
  ]) cases.push({ fn: "jadikanDinamis", args: [p, o], ...run(() => q.jadikanDinamis(p, o)) });
  cases.push({ fn: "jadikanStatis", args: [p], ...run(() => q.jadikanStatis(p)) });
  cases.push({ fn: "ambilMerchant", args: [p], ...run(() => q.ambilMerchant(p)) });
  for (const o of [{ amount: 500 }, { fee: null }, {}]) cases.push({ fn: "ubahNominal", args: [p, o], ...run(() => q.ubahNominal(p, o)) });
  for (const o of [
    { merchantName: "Baru" }, { merchantCity: "Jakarta" }, { postalCode: "12345" }, { postalCode: null }, { merchantName: "Baru", merchantCity: "Jkt", postalCode: "1" },
    {}, { merchantName: "" }, { merchantName: "X".repeat(26) }, { merchantCity: "Y".repeat(16) }, { postalCode: "Z".repeat(11) },
  ]) cases.push({ fn: "ubahMerchant", args: [p, o], ...run(() => q.ubahMerchant(p, o)) });
}
for (const p of dynamics.slice(0, 6)) {
  const dyn = p;
  cases.push({ fn: "jadikanStatis", args: [dyn], ...run(() => q.jadikanStatis(dyn)) });
  cases.push({ fn: "ambilMerchant", args: [dyn], ...run(() => q.ambilMerchant(dyn)) });
  cases.push({ fn: "jadikanDinamis", args: [dyn, { amount: 777 }], ...run(() => q.jadikanDinamis(dyn, { amount: 777 })) });
  for (const o of [
    { amount: 500 }, { amount: "99.5" }, { fee: null }, { fee: { type: "prompt" } }, { fee: { type: "fixed", amount: 100 } },
    { fee: { type: "percent", percent: 3 } }, { amount: 500, fee: null }, {}, { amount: -1 }, { fee: { type: "q" } },
  ]) cases.push({ fn: "ubahNominal", args: [dyn, o], ...run(() => q.ubahNominal(dyn, o)) });
}
for (const bad of ["", "abc", statics[0]?.slice(0, -4) + "0000"]) {
  cases.push({ fn: "jadikanDinamis", args: [bad, { amount: 100 }], ...run(() => q.jadikanDinamis(bad, { amount: 100 })) });
  cases.push({ fn: "jadikanStatis", args: [bad], ...run(() => q.jadikanStatis(bad)) });
  cases.push({ fn: "ubahNominal", args: [bad, { amount: 100 }], ...run(() => q.ubahNominal(bad, { amount: 100 })) });
  cases.push({ fn: "ubahMerchant", args: [bad, { merchantName: "X" }], ...run(() => q.ubahMerchant(bad, { merchantName: "X" })) });
  cases.push({ fn: "ambilMerchant", args: [bad], ...run(() => q.ambilMerchant(bad)) });
}

writeFileSync(new URL("../golden.json", import.meta.url), JSON.stringify(cases));
console.log(cases.length, "kasus,", cases.filter((c) => c.err).length, "error");
