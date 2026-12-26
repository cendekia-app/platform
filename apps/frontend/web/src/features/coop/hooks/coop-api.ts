import {
  addCoopMember,
  approveCoopProfit,
  askCoopCorrection,
  changeCoopOrder,
  type CoopCash,
  type CoopCorrections,
  type CoopCountForm,
  type CoopGoodsForm,
  type CoopJoined,
  type CoopMemberAccount,
  type CoopMemberForm,
  type CoopMembers,
  type CoopMine,
  type CoopMoneyForm,
  type CoopOrderChange,
  type CoopOrders,
  type CoopPeople,
  type CoopProduct,
  type CoopProductChange,
  type CoopProductForm,
  type CoopProducts,
  type CoopProfitApproval,
  type CoopProfitForm,
  type CoopReturnForm,
  type CoopRules,
  type CoopRulesForm,
  type CoopSaleForm,
  type CoopSales,
  type CoopSavingsForm,
  type CoopStaffList,
  type CoopYear,
  countCoopGoods,
  createCoopProduct,
  decideCoopCorrection,
  endCoopMembership,
  getCoopCash,
  getCoopMember,
  getCoopRules,
  getCoopYear,
  getMyCoop,
  listCoopCorrections,
  listCoopMembers,
  listCoopOrders,
  listCoopPeople,
  listCoopProducts,
  listCoopSales,
  listCoopStaff,
  prepareCoopProfit,
  receiveCoopGoods,
  recordCoopMoney,
  recordCoopSale,
  recordCoopSavings,
  returnCoopSale,
  setCoopRules,
  updateCoopProduct,
} from "@cendekia/api-client/coop";

import { json, ok } from "~/api/desk-requests";

/** Nothing about somebody's savings may stay in the browser's cache. */
const read = (unit: string) => ({ ...json(unit), cache: "no-store" as const });
/** A retry after a lost answer carries the same key, so nothing is recorded twice. */
const once = (unit: string, key: string) => ({
  headers: { ...json(unit).headers, "Idempotency-Key": key },
});
const at = (unit: string, version: number) => ({
  headers: { ...json(unit).headers, "If-Match": `"${version}"` },
});

export const keys = {
  all: (unit: string) => ["coop", unit],
  mine: (unit: string) => ["coop", unit, "mine"],
  rules: (unit: string) => ["coop", unit, "rules"],
  staff: (unit: string) => ["coop", unit, "staff"],
  members: (unit: string) => ["coop", unit, "members"],
  member: (unit: string, id: string) => ["coop", unit, "members", id],
  people: (unit: string) => ["coop", unit, "people"],
  cash: (unit: string) => ["coop", unit, "cash"],
  corrections: (unit: string) => ["coop", unit, "corrections"],
  products: (unit: string) => ["coop", unit, "products"],
  sales: (unit: string) => ["coop", unit, "sales"],
  orders: (unit: string) => ["coop", unit, "orders"],
  year: (unit: string, year: number) => ["coop", unit, "year", year],
};

export const coopApi = {
  mine: (unit: string) => ok<CoopMine>(getMyCoop(read(unit))),
  rules: (unit: string) => ok<CoopRules>(getCoopRules(read(unit))),
  saveRules: (unit: string, version: number, form: CoopRulesForm) =>
    setCoopRules(form, at(unit, version)),
  staff: (unit: string) => ok<CoopStaffList>(listCoopStaff(json(unit))),
  members: (unit: string) => ok<CoopMembers>(listCoopMembers(read(unit))),
  member: (unit: string, id: string) => ok<CoopMemberAccount>(getCoopMember(id, read(unit))),
  people: (unit: string) => ok<CoopPeople>(listCoopPeople(read(unit))),
  join: (unit: string, form: CoopMemberForm) => ok<CoopJoined>(addCoopMember(form, json(unit))),
  leave: (unit: string, key: string, id: string, via: "cash" | "bank") =>
    ok(endCoopMembership(id, { via }, once(unit, key))),

  save: (unit: string, key: string, form: CoopSavingsForm) =>
    ok(recordCoopSavings(form, once(unit, key))),
  cash: (unit: string) => ok<CoopCash>(getCoopCash(read(unit))),
  pay: (unit: string, key: string, form: CoopMoneyForm) =>
    ok(recordCoopMoney(form, once(unit, key))),
  corrections: (unit: string) => ok<CoopCorrections>(listCoopCorrections(read(unit))),
  askCorrection: (unit: string, movement: string, reason: string) =>
    askCoopCorrection(movement, { reason }, json(unit)),
  decide: (unit: string, id: string, approve: boolean) =>
    decideCoopCorrection(id, { approve }, json(unit)),

  products: (unit: string) => ok<CoopProducts>(listCoopProducts(read(unit))),
  addProduct: (unit: string, form: CoopProductForm) => ok(createCoopProduct(form, json(unit))),
  saveProduct: (
    unit: string,
    { id, version }: Pick<CoopProduct, "id" | "version">,
    form: CoopProductChange,
  ) => updateCoopProduct(id, form, at(unit, version)),
  receive: (unit: string, key: string, form: CoopGoodsForm) =>
    ok(receiveCoopGoods(form, once(unit, key))),
  count: (unit: string, key: string, form: CoopCountForm) =>
    ok(countCoopGoods(form, once(unit, key))),

  sales: (unit: string) => ok<CoopSales>(listCoopSales(read(unit))),
  sell: (unit: string, key: string, form: CoopSaleForm) =>
    ok(recordCoopSale(form, once(unit, key))),
  takeBack: (unit: string, key: string, sale: string, form: CoopReturnForm) =>
    ok(returnCoopSale(sale, form, once(unit, key))),
  orders: (unit: string) => ok<CoopOrders>(listCoopOrders(read(unit))),
  changeOrder: (unit: string, id: string, form: CoopOrderChange) =>
    changeCoopOrder(id, form, json(unit)),

  year: (unit: string, year: number) => ok<CoopYear>(getCoopYear(year, read(unit))),
  prepare: (unit: string, year: number, form: CoopProfitForm) =>
    prepareCoopProfit(year, form, json(unit)),
  approve: (unit: string, year: number, form: CoopProfitApproval) =>
    approveCoopProfit(year, form, json(unit)),
};
