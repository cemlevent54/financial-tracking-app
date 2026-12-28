import assert from "node:assert/strict";
import { test } from "node:test";
import type { ParsedTransaction } from "./api/transactions";
import { draftToForm } from "./quick-add.ts";

const draft: ParsedTransaction = {
  type: "expense",
  transfer_direction: null,
  amount: 450,
  currency: "TRY",
  transaction_date: "2026-03-17",
  category_id: "cat-market",
  account_id: null,
  status: "paid",
  note: "Migros",
  missing: [],
};

test("taslak yoksa boş form", () => {
  const s = draftToForm(null, "2026-03-18");
  assert.equal(s.form.type, "expense");
  assert.equal(s.form.transaction_date, "2026-03-18");
  assert.equal(s.form.status, "paid");
  assert.equal(s.amountInput, "");
  assert.deepEqual(s.missing, []);
  assert.equal(s.showStatus, false);
});

test("tam taslak uyarısız dolar", () => {
  const s = draftToForm(draft, "2026-03-18");
  assert.equal(s.amountInput, "450");
  assert.equal(s.form.category_id, "cat-market");
  assert.equal(s.form.account_id, "");
  assert.equal(s.form.transaction_date, "2026-03-17");
  assert.deepEqual(s.missing, []);
  assert.equal(s.multiple, false);
});

test("eksik alanlar işaretlenir, birden çok işlem ayrı bildirilir", () => {
  const s = draftToForm(
    {
      ...draft,
      amount: null,
      category_id: null,
      transaction_date: null,
      status: null,
      missing: ["amount", "transaction_date", "category_id", "multiple_transactions"],
    },
    "2026-03-18",
  );
  assert.deepEqual(s.missing, ["amount", "transaction_date", "category_id"]);
  assert.equal(s.multiple, true);
  assert.equal(s.amountInput, "");
  assert.equal(s.form.category_id, "");
  assert.equal(s.form.transaction_date, "2026-03-18");
});

test("transfer yönü ve bekleyen durum korunur", () => {
  const s = draftToForm({ ...draft, type: "transfer", transfer_direction: "in", status: "pending" }, "2026-03-18");
  assert.equal(s.form.transfer_direction, "in");
  assert.equal(s.form.status, "pending");
  assert.equal(s.showStatus, true);
});
