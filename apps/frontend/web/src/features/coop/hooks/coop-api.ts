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
import { uncachedJson, idempotentJson, jsonAtVersion } from "~/api/unit-requests";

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
  mine: (unit: string) => ok<CoopMine>(getMyCoop(uncachedJson(unit))),
  rules: (unit: string) => ok<CoopRules>(getCoopRules(uncachedJson(unit))),
  saveRules: (unit: string, version: number, form: CoopRulesForm) =>
    setCoopRules(form, jsonAtVersion(unit, version)),
  staff: (unit: string) => ok<CoopStaffList>(listCoopStaff(json(unit))),
  members: (unit: string) => ok<CoopMembers>(listCoopMembers(uncachedJson(unit))),
  member: (unit: string, id: string) =>
    ok<CoopMemberAccount>(getCoopMember(id, uncachedJson(unit))),
  people: (unit: string) => ok<CoopPeople>(listCoopPeople(uncachedJson(unit))),
  join: (unit: string, form: CoopMemberForm) => ok<CoopJoined>(addCoopMember(form, json(unit))),
  leave: (unit: string, key: string, id: string, via: "cash" | "bank") =>
    ok(endCoopMembership(id, { via }, idempotentJson(unit, key))),

  save: (unit: string, key: string, form: CoopSavingsForm) =>
    ok(recordCoopSavings(form, idempotentJson(unit, key))),
  cash: (unit: string) => ok<CoopCash>(getCoopCash(uncachedJson(unit))),
  pay: (unit: string, key: string, form: CoopMoneyForm) =>
    ok(recordCoopMoney(form, idempotentJson(unit, key))),
  corrections: (unit: string) => ok<CoopCorrections>(listCoopCorrections(uncachedJson(unit))),
  askCorrection: (unit: string, movement: string, reason: string) =>
    askCoopCorrection(movement, { reason }, json(unit)),
  decide: (unit: string, id: string, approve: boolean) =>
    decideCoopCorrection(id, { approve }, json(unit)),

  products: (unit: string) => ok<CoopProducts>(listCoopProducts(uncachedJson(unit))),
  addProduct: (unit: string, form: CoopProductForm) => ok(createCoopProduct(form, json(unit))),
  saveProduct: (
    unit: string,
    { id, version }: Pick<CoopProduct, "id" | "version">,
    form: CoopProductChange,
  ) => updateCoopProduct(id, form, jsonAtVersion(unit, version)),
  receive: (unit: string, key: string, form: CoopGoodsForm) =>
    ok(receiveCoopGoods(form, idempotentJson(unit, key))),
  count: (unit: string, key: string, form: CoopCountForm) =>
    ok(countCoopGoods(form, idempotentJson(unit, key))),

  sales: (unit: string) => ok<CoopSales>(listCoopSales(uncachedJson(unit))),
  sell: (unit: string, key: string, form: CoopSaleForm) =>
    ok(recordCoopSale(form, idempotentJson(unit, key))),
  takeBack: (unit: string, key: string, sale: string, form: CoopReturnForm) =>
    ok(returnCoopSale(sale, form, idempotentJson(unit, key))),
  orders: (unit: string) => ok<CoopOrders>(listCoopOrders(uncachedJson(unit))),
  changeOrder: (unit: string, id: string, form: CoopOrderChange) =>
    changeCoopOrder(id, form, json(unit)),

  year: (unit: string, year: number) => ok<CoopYear>(getCoopYear(year, uncachedJson(unit))),
  prepare: (unit: string, year: number, form: CoopProfitForm) =>
    prepareCoopProfit(year, form, json(unit)),
  approve: (unit: string, year: number, form: CoopProfitApproval) =>
    approveCoopProfit(year, form, json(unit)),
};
