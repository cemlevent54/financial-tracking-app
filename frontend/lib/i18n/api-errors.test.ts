// Çalıştır: npm test (Node yerleşik test runner, ek bağımlılık yok)
import { test } from "node:test";
import assert from "node:assert/strict";
import { isErrorCode, localizeApiError, NETWORK_ERROR_STATUS } from "./api-errors.ts";

const err = (code: string, details: Record<string, unknown> | null = null, request_id = "req1") => ({
  message: "ignored",
  error: { code, module: "dividends", request_id, details },
});

test("kod katalogdan iki dilde çevrilir", () => {
  assert.equal(localizeApiError(err("auth.invalid_credentials"), 401, "tr"), "E-posta veya parola hatalı.");
  assert.equal(localizeApiError(err("auth.invalid_credentials"), 401, "en"), "Invalid email or password");
  assert.equal(localizeApiError(err("dividends.not_found"), 404, "tr"), "Temettü bulunamadı.");
});

test("{field} ayrıntısı seçili dilde alan etiketiyle doldurulur", () => {
  const body = err("common.invalid_date", { field: "payment_date" });
  assert.equal(localizeApiError(body, 400, "tr"), "Ödeme tarihi geçersiz; beklenen biçim YYYY-AA-GG.");
  assert.equal(localizeApiError(body, 400, "en"), "Invalid Payment date, expected YYYY-MM-DD");
  assert.equal(
    localizeApiError(err("common.out_of_range", { field: "month", min: 1, max: 12 }), 400, "tr"),
    "Ay 1 ile 12 arasında olmalı.",
  );
  assert.equal(
    localizeApiError(err("common.invalid_enum", { field: "currency", allowed: "TRY, USD" }), 400, "tr"),
    "Para birimi için geçersiz değer (izin verilen: TRY, USD).",
  );
});

test("5xx: iç ayrıntı yok, istek kimliği eklenir", () => {
  assert.equal(
    localizeApiError(err("common.internal", null, "ab12"), 500, "tr"),
    "Sunucuda beklenmeyen bir hata oluştu. Biraz sonra tekrar dene. (Ref: ab12)",
  );
  assert.equal(localizeApiError({ message: "pq: column x" }, 500, "en"), "Internal server error");
});

test("ağ hatası ve kodsuz yanıtlar durum koduna düşer", () => {
  assert.match(localizeApiError(null, NETWORK_ERROR_STATUS, "tr"), /Sunucuya ulaşılamadı/);
  assert.match(localizeApiError({ message: "Too Many Requests" }, 429, "tr"), /Çok fazla istek/);
  assert.equal(localizeApiError({ message: "something odd" }, 400, "en"), "something odd");
  assert.equal(localizeApiError({ message: "something odd" }, 400, "tr"), "İstek geçersiz: something odd");
});

test("bilinmeyen kod yedeğe düşer", () => {
  assert.equal(isErrorCode("nope.nope"), false);
  assert.equal(localizeApiError(err("nope.nope"), 404, "tr"), "Kayıt bulunamadı: ignored");
});
