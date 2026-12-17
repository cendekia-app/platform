import assert from "node:assert/strict";
import test from "node:test";

import {
  CreateCreditAdjustmentBody,
  CreateTopUpRequestBody,
  UpdateCreditAlertBody,
  UpdatePlanBody,
  VerifyTopUpRequestBody,
} from "./src/gen/billing.ts";

test("a plan change requires a field", () => {
  assert.equal(UpdatePlanBody.safeParse({}).success, false);
  assert.equal(UpdatePlanBody.safeParse({ active: false }).success, true);
});

test("request bodies reject unknown keys", () => {
  assert.equal(CreateTopUpRequestBody.safeParse({ amount: 100000, unitId: "x" }).success, false);
  assert.equal(UpdateCreditAlertBody.safeParse({ lowBalanceAlert: 1, extra: 1 }).success, false);
});

test("top-up amounts stay within Rp10.000 to Rp50.000.000", () => {
  assert.equal(CreateTopUpRequestBody.safeParse({ amount: 9999 }).success, false);
  assert.equal(CreateTopUpRequestBody.safeParse({ amount: 10000 }).success, true);
  assert.equal(CreateTopUpRequestBody.safeParse({ amount: 50000001 }).success, false);
});

test("a bank reference has only plain characters and single inner spaces", () => {
  const transfer = { receivedAmount: 1, receivedOn: "2027-01-15" };
  assert.equal(
    VerifyTopUpRequestBody.safeParse({ ...transfer, bankReference: "TRF 2027/01-001" }).success,
    true,
  );
  assert.equal(
    VerifyTopUpRequestBody.safeParse({ ...transfer, bankReference: "a;b" }).success,
    false,
  );
  for (const bankReference of [" ABC123", "ABC123 ", "ABC  123"]) {
    assert.equal(VerifyTopUpRequestBody.safeParse({ ...transfer, bankReference }).success, false);
  }
});

test("an adjustment needs a reason of 10 characters or more", () => {
  assert.equal(
    CreateCreditAdjustmentBody.safeParse({ amount: -5000, reason: "singkat" }).success,
    false,
  );
  assert.equal(
    CreateCreditAdjustmentBody.safeParse({ amount: -5000, reason: "Koreksi salah catat" }).success,
    true,
  );
});

test("an adjustment amount is never zero and may be either sign", () => {
  const reason = "Koreksi salah catat";
  for (const amount of [-1000000000, -1, 1, 1000000000]) {
    assert.equal(CreateCreditAdjustmentBody.safeParse({ amount, reason }).success, true);
  }
  for (const amount of [0, -1000000001, 1000000001, 1.5]) {
    assert.equal(CreateCreditAdjustmentBody.safeParse({ amount, reason }).success, false);
  }
});
