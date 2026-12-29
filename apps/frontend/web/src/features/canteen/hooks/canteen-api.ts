import {
  askPocketCorrection,
  type CanteenStall,
  type CanteenStaff,
  type CanteenStalls,
  createStall,
  decidePocketCorrection,
  findStallBuyer,
  getPocketMonth,
  getPocketRules,
  getPupilPocketMoney,
  listCanteenStaff,
  listPocketCorrections,
  listPocketMoney,
  listStallBuyers,
  listStalls,
  listStallSales,
  moveKeeperCash,
  payStall,
  type PocketBatchForm,
  type PocketCorrections,
  type PocketMoney,
  type PocketMonth,
  type PocketRules,
  type PocketRulesForm,
  type PocketTransferForm,
  type PupilPocketMoney,
  recordPocketMoney,
  recordSale,
  refundSale,
  setPocketRules,
  setPupilLimit,
  setStallMenu,
  type StallBuyer,
  type StallBuyers,
  type StallChange,
  type StallForm,
  type StallMenuForm,
  type StallPaymentForm,
  type StallSale,
  type StallSaleForm,
  type StallSales,
  updateStall,
} from "@cendekia/api-client/canteen";

import { json, ok } from "~/api/desk-requests";
import { uncachedJson, idempotentJson, jsonAtVersion } from "~/api/unit-requests";

type Stall = Pick<CanteenStall, "id" | "version">;

export const keys = {
  all: (unit: string) => ["canteen", unit],
  money: (unit: string) => ["canteen", unit, "money"],
  pupil: (unit: string, id: string) => ["canteen", unit, "money", id],
  corrections: (unit: string) => ["canteen", unit, "corrections"],
  rules: (unit: string) => ["canteen", unit, "rules"],
  month: (unit: string, month: string) => ["canteen", unit, "month", month],
  stalls: (unit: string) => ["canteen", unit, "stalls"],
  buyers: (unit: string, stall: string) => ["canteen", unit, "buyers", stall],
  sales: (unit: string, stall: string) => ["canteen", unit, "sales", stall],
  staff: (unit: string) => ["canteen", unit, "staff"],
};

export const canteenApi = {
  money: (unit: string) => ok<PocketMoney>(listPocketMoney(uncachedJson(unit))),
  pupil: (unit: string, id: string) =>
    ok<PupilPocketMoney>(getPupilPocketMoney(id, uncachedJson(unit))),
  record: (unit: string, key: string, form: PocketBatchForm) =>
    ok(recordPocketMoney(form, idempotentJson(unit, key))),
  move: (unit: string, key: string, form: PocketTransferForm) =>
    ok(moveKeeperCash(form, idempotentJson(unit, key))),
  setLimit: (unit: string, id: string, dailyLimit?: number) =>
    setPupilLimit(id, dailyLimit === undefined ? {} : { dailyLimit }, json(unit)),

  corrections: (unit: string) => ok<PocketCorrections>(listPocketCorrections(uncachedJson(unit))),
  askCorrection: (unit: string, movement: string, reason: string) =>
    askPocketCorrection(movement, { reason }, json(unit)),
  decide: (unit: string, id: string, approve: boolean) =>
    decidePocketCorrection(id, { approve }, json(unit)),

  rules: (unit: string) => ok<PocketRules>(getPocketRules(uncachedJson(unit))),
  saveRules: (unit: string, version: number, form: PocketRulesForm) =>
    setPocketRules(form, jsonAtVersion(unit, version)),
  month: (unit: string, month: string) =>
    ok<PocketMonth>(getPocketMonth(month, uncachedJson(unit))),
  staff: (unit: string) => ok<CanteenStaff>(listCanteenStaff(json(unit))),

  stalls: (unit: string) => ok<CanteenStalls>(listStalls(uncachedJson(unit))),
  addStall: (unit: string, form: StallForm) => ok(createStall(form, json(unit))),
  saveStall: (unit: string, { id, version }: Stall, form: StallChange) =>
    updateStall(id, form, jsonAtVersion(unit, version)),
  saveMenu: (unit: string, { id, version }: Stall, form: StallMenuForm) =>
    setStallMenu(id, form, jsonAtVersion(unit, version)),
  pay: (unit: string, key: string, stall: string, form: StallPaymentForm) =>
    ok(payStall(stall, form, idempotentJson(unit, key))),

  buyers: (unit: string, stall: string) =>
    ok<StallBuyers>(listStallBuyers(stall, uncachedJson(unit))),
  buyerOf: (unit: string, stall: string, card: string) =>
    ok<StallBuyer>(findStallBuyer(stall, { card }, uncachedJson(unit))),
  sell: (unit: string, stall: string, key: string, form: StallSaleForm, signal: AbortSignal) =>
    ok<StallSale>(recordSale(stall, form, { ...idempotentJson(unit, key), signal })),
  sales: (unit: string, stall: string) => ok<StallSales>(listStallSales(stall, uncachedJson(unit))),
  refund: (unit: string, sale: string) => refundSale(sale, json(unit)),
};
