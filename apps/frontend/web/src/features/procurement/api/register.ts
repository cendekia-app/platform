import * as api from "@cendekia/api-client/procurement";
import type {
  GoodsRegister,
  ProcurementSaved,
  PurchaseRegister,
} from "@cendekia/api-client/procurement";

import { allPages } from "~/api/all-pages";
import { json, ok } from "~/api/desk-requests";

async function register<R extends PurchaseRegister | GoodsRegister | api.RepairRegister>(
  load: (cursor?: string) => Promise<R>,
): Promise<R> {
  const first = await load();
  if (!first.nextCursor) return first;
  const items = await allPages<R["items"][number]>(async (cursor) =>
    cursor ? load(cursor) : first,
  );
  return { ...first, items, nextCursor: undefined };
}

export function schoolRegister(unit: string) {
  const read = { ...json(unit), cache: "no-store" as const };
  const write = (key: string, version?: number) => ({
    headers: {
      ...json(unit).headers,
      "Idempotency-Key": key,
      ...(version === undefined ? {} : { "If-Match": `"${version}"` }),
    },
  });
  return {
    purchases: () =>
      register((cursor) => ok<PurchaseRegister>(api.listPurchases({ cursor }, read))),
    repairs: () => register((cursor) => ok<api.RepairRegister>(api.listRepairs({ cursor }, read))),
    photos: (id: string) => ok<api.RepairPhotos>(api.repairPhotos(id, read)),
    reportRepair: (key: string, body: api.RepairReport) =>
      ok<ProcurementSaved>(api.reportRepair(body, write(key))),
    planMaintenance: (key: string, body: api.MaintenancePlan) =>
      ok<ProcurementSaved>(api.planMaintenance(body, write(key))),
    assignRepair: (key: string, row: ProcurementSaved, body: api.RepairAssignment) =>
      ok<ProcurementSaved>(api.assignRepair(row.id, body, write(key, row.version))),
    requestRepairParts: (key: string, row: ProcurementSaved, body: api.PurchaseRequest) =>
      ok<ProcurementSaved>(api.requestRepairParts(row.id, body, write(key, row.version))),
    closeRepair: (key: string, row: ProcurementSaved, body: api.RepairCompletion) =>
      ok<ProcurementSaved>(api.closeRepair(row.id, body, write(key, row.version))),
    goods: () => register((cursor) => ok<GoodsRegister>(api.listSchoolGoods({ cursor }, read))),
    setPurchaseRules: (key: string, version: number, body: api.PurchaseRules) =>
      ok<ProcurementSaved>(api.setPurchaseRules(body, write(key, version))),
    requestPurchase: (key: string, body: api.PurchaseRequest) =>
      ok<ProcurementSaved>(api.requestPurchase(body, write(key))),
    decidePurchase: (key: string, row: ProcurementSaved, body: api.PurchaseDecision) =>
      ok<ProcurementSaved>(api.decidePurchase(row.id, body, write(key, row.version))),
    recordFoundationDecision: (key: string, row: ProcurementSaved, body: api.FoundationDecision) =>
      ok<ProcurementSaved>(api.recordFoundationDecision(row.id, body, write(key, row.version))),
    orderPurchase: (key: string, row: ProcurementSaved, body: api.PurchaseOrder) =>
      ok<ProcurementSaved>(api.orderPurchase(row.id, body, write(key, row.version))),
    receivePurchase: (key: string, row: ProcurementSaved, body: api.PurchaseDelivery) =>
      ok<ProcurementSaved>(api.receivePurchase(row.id, body, write(key, row.version))),
    invoicePurchase: (key: string, row: ProcurementSaved, body: api.PurchaseInvoice) =>
      ok<ProcurementSaved>(api.invoicePurchase(row.id, body, write(key, row.version))),
    recordPurchasePayment: (key: string, row: ProcurementSaved, body: api.PurchasePayment) =>
      ok<ProcurementSaved>(api.recordPurchasePayment(row.id, body, write(key, row.version))),
    correctPurchasePayment: (key: string, row: ProcurementSaved, body: api.PurchaseCorrection) =>
      ok<ProcurementSaved>(api.correctPurchasePayment(row.id, body, write(key, row.version))),
    reviewPurchaseCorrection: (key: string, row: ProcurementSaved, body: api.PurchaseDecision) =>
      ok<ProcurementSaved>(api.reviewPurchaseCorrection(row.id, body, write(key, row.version))),
    registerSchoolGoods: (key: string, body: api.GoodsRegistration) =>
      ok<ProcurementSaved>(api.registerSchoolGoods(body, write(key))),
    moveSchoolGoods: (key: string, row: ProcurementSaved, body: api.GoodsLocation) =>
      ok<ProcurementSaved>(api.moveSchoolGoods(row.id, body, write(key, row.version))),
    lendSchoolGoods: (key: string, row: ProcurementSaved, body: api.GoodsLoan) =>
      ok<ProcurementSaved>(api.lendSchoolGoods(row.id, body, write(key, row.version))),
    returnSchoolGoods: (key: string, row: ProcurementSaved, body: api.GoodsReturn) =>
      ok<ProcurementSaved>(api.returnSchoolGoods(row.id, body, write(key, row.version))),
    countSchoolGoods: (key: string, row: ProcurementSaved, body: api.GoodsCount) =>
      ok<ProcurementSaved>(api.countSchoolGoods(row.id, body, write(key, row.version))),
    adjustSchoolSupply: (key: string, row: ProcurementSaved, body: api.GoodsAdjustment) =>
      ok<ProcurementSaved>(api.adjustSchoolSupply(row.id, body, write(key, row.version))),
    retireSchoolGoods: (key: string, row: ProcurementSaved, body: api.GoodsRetirement) =>
      ok<ProcurementSaved>(api.retireSchoolGoods(row.id, body, write(key, row.version))),
  };
}

export type Register = ReturnType<typeof schoolRegister>;
