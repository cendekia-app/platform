import { ApiError } from "@cendekia/api-client";
import {
  getPlan,
  lookupPlan,
  getCreditBalance,
  getCreditUsage,
  getFoundationInvoice,
  getInvoice,
  listFoundationInvoices,
  listInvoices,
  listCreditTariffs,
  listCreditEntries,
  listTopUpRequests,
  createTopUpRequest,
  cancelTopUpRequest,
} from "@cendekia/api-client/billing";
import {
  getCurrentAgreement,
  getStudentQuota,
  listUnitEntitlements,
} from "@cendekia/api-client/entitlement";

import type { BillingRepository } from "../model/billing-repository";

function options(unit: string | null, key?: string) {
  const headers: Record<string, string> = unit ? { "X-Unit-ID": unit } : {};
  if (key) headers["Idempotency-Key"] = key;
  return { headers, cache: "no-store", redirect: "error" } as const;
}
const whole = (foundation: string) =>
  ({ ...options(null), headers: { "X-Foundation-ID": foundation } }) as const;
const isProblem = (error: unknown, slug: string) =>
  error instanceof ApiError && error.status === 404 && !!error.type?.endsWith("/" + slug);

async function current(unit: string) {
  try {
    const result = await getCurrentAgreement(options(unit));
    if (result.status !== 200) throw new Error();
    return result.data;
  } catch (error) {
    if (isProblem(error, "no-agreement")) return null;
    throw error;
  }
}
async function planByCode(unit: string, code: string) {
  try {
    const match = await lookupPlan({ code }, options(unit));
    if (match.status !== 200) throw new Error();
    const plan = await getPlan(match.data.id, options(unit));
    if (plan.status !== 200 || plan.data.code !== code) throw new Error();
    return plan.data;
  } catch (error) {
    // The period, quota and modules still stand without the plan's own details.
    if (isProblem(error, "plan-not-found")) return null;
    throw error;
  }
}
export const billingApi: BillingRepository = {
  async subscription(unit) {
    const agreement = await current(unit);
    if (!agreement) return null;
    const [plan, quota, modules] = await Promise.all([
      planByCode(unit, agreement.planCode),
      getStudentQuota(options(unit)),
      listUnitEntitlements({ limit: 200 }, options(unit)),
    ]);
    if (quota.status !== 200 || modules.status !== 200) throw new Error();
    return { agreement, plan, quota: quota.data, modules: modules.data.items };
  },
  // One page: a foundation gets a few invoices a year, and the server gives up to 200 at once.
  async invoices({ unit, foundation }) {
    const page = { limit: 200 };
    const result = foundation
      ? await listFoundationInvoices(page, whole(foundation))
      : await listInvoices(page, options(unit));
    if (result.status !== 200) throw new Error();
    return result.data.items;
  },
  async invoice({ unit, foundation }, id) {
    const result = foundation
      ? await getFoundationInvoice(id, whole(foundation))
      : await getInvoice(id, options(unit));
    if (result.status !== 200) throw new Error();
    return result.data;
  },
  async wallet(unit, month) {
    const opts = options(unit);
    const [balance, usage, tariffs, requests] = await Promise.all([
      getCreditBalance(opts),
      getCreditUsage({ month }, opts),
      listCreditTariffs(opts),
      listTopUpRequests({ status: "pending" }, opts),
    ]);
    if (
      balance.status !== 200 ||
      usage.status !== 200 ||
      tariffs.status !== 200 ||
      requests.status !== 200
    )
      throw new Error();
    return {
      balance: balance.data,
      usage: usage.data,
      tariffs: tariffs.data.items,
      requests: requests.data.items,
    };
  },
  async entries(unit, params) {
    const result = await listCreditEntries(params, options(unit));
    if (result.status !== 200) throw new Error();
    return result.data;
  },
  async request(unit, amount, key) {
    const result = await createTopUpRequest({ amount }, options(unit, key));
    if (result.status !== 201) throw new Error();
    return result.data;
  },
  async cancel(unit, id, key) {
    const result = await cancelTopUpRequest(id, options(unit, key));
    if (result.status !== 200) throw new Error();
  },
};
