// Çalıştır: npm test (Node yerleşik test runner, ek bağımlılık yok)
import { test } from "node:test";
import assert from "node:assert/strict";
import { convertAmount, formatCurrency } from "./currency.ts";

test("aynı birimde çevrim yapılmaz", () => {
  assert.equal(convertAmount(123, "TRY", "TRY", null), 123);
});

test("TRY → USD kura bölünür, USD → TRY kurla çarpılır", () => {
  assert.equal(convertAmount(8000, "TRY", "USD", 40), 200);
  assert.equal(convertAmount(200, "USD", "TRY", 40), 8000);
});

test("kur yoksa / geçersizse null döner (yanlış sayı göstermemek için)", () => {
  assert.equal(convertAmount(100, "TRY", "USD", null), null);
  assert.equal(convertAmount(100, "TRY", "USD", 0), null);
  assert.equal(convertAmount(100, "USD", "TRY", -5), null);
  assert.equal(convertAmount(100, "USD", "TRY", Number.NaN), null);
});

test("formatCurrency tr-TR biçimi", () => {
  assert.match(formatCurrency(12500, "TRY", false), /12\.500/);
  assert.match(formatCurrency(1234.5, "USD"), /\$1\.234,50/);
});
