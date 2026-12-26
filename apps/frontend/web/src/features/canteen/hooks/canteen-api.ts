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

/** Nothing about a pupil's money may stay in the browser's cache. */
const read = (unit: string) => ({ ...json(unit), cache: "no-store" as const });
/** A retry after a lost answer carries the same key, so no money is recorded twice. */
const once = (unit: string, key: string) => ({
  headers: { ...json(unit).headers, "Idempotency-Key": key },
});
const at = (unit: string, version: number) => ({
  headers: { ...json(unit).headers, "If-Match": `"${version}"` },
});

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
  money: (unit: string) => ok<PocketMoney>(listPocketMoney(read(unit))),
  pupil: (unit: string, id: string) => ok<PupilPocketMoney>(getPupilPocketMoney(id, read(unit))),
  record: (unit: string, key: string, form: PocketBatchForm) =>
    ok(recordPocketMoney(form, once(unit, key))),
  move: (unit: string, key: string, form: PocketTransferForm) =>
    ok(moveKeeperCash(form, once(unit, key))),
  setLimit: (unit: string, id: string, dailyLimit?: number) =>
    setPupilLimit(id, dailyLimit === undefined ? {} : { dailyLimit }, json(unit)),

  corrections: (unit: string) => ok<PocketCorrections>(listPocketCorrections(read(unit))),
  askCorrection: (unit: string, movement: string, reason: string) =>
    askPocketCorrection(movement, { reason }, json(unit)),
  decide: (unit: string, id: string, approve: boolean) =>
    decidePocketCorrection(id, { approve }, json(unit)),

  rules: (unit: string) => ok<PocketRules>(getPocketRules(read(unit))),
  saveRules: (unit: string, version: number, form: PocketRulesForm) =>
    setPocketRules(form, at(unit, version)),
  month: (unit: string, month: string) => ok<PocketMonth>(getPocketMonth(month, read(unit))),
  staff: (unit: string) => ok<CanteenStaff>(listCanteenStaff(json(unit))),

  stalls: (unit: string) => ok<CanteenStalls>(listStalls(read(unit))),
  addStall: (unit: string, form: StallForm) => ok(createStall(form, json(unit))),
  saveStall: (unit: string, { id, version }: Stall, form: StallChange) =>
    updateStall(id, form, at(unit, version)),
  saveMenu: (unit: string, { id, version }: Stall, form: StallMenuForm) =>
    setStallMenu(id, form, at(unit, version)),
  pay: (unit: string, key: string, stall: string, form: StallPaymentForm) =>
    ok(payStall(stall, form, once(unit, key))),

  buyers: (unit: string, stall: string) => ok<StallBuyers>(listStallBuyers(stall, read(unit))),
  buyerOf: (unit: string, stall: string, card: string) =>
    ok<StallBuyer>(findStallBuyer(stall, { card }, read(unit))),
  sell: (unit: string, stall: string, key: string, form: StallSaleForm, signal: AbortSignal) =>
    ok<StallSale>(recordSale(stall, form, { ...once(unit, key), signal })),
  sales: (unit: string, stall: string) => ok<StallSales>(listStallSales(stall, read(unit))),
  refund: (unit: string, sale: string) => refundSale(sale, json(unit)),
};
