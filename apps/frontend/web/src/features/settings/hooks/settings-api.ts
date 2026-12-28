import {
  approvePolicyChange,
  archiveCustomField,
  createCustomField,
  createPolicyChange,
  listCustomFields,
  listNumberSeries,
  listPolicies,
  listPolicyChanges,
  rejectPolicyChange,
  updateCustomField,
  updateNumberSeries,
  withdrawPolicyChange,
  type ListPolicyChangesParams,
} from "@cendekia/api-client/setting";

import { memberNames } from "~/api/member-names";

import type { PolicyChange, SettingsRepository } from "../model/settings-repository";

// A request that outlives this has an unknown outcome; the screen says so instead of spinning.
const timeout = 15_000;

function options(unit: string, key?: string) {
  const headers: Record<string, string> = { "X-Unit-ID": unit };
  if (key) headers["Idempotency-Key"] = key;
  return { headers, cache: "no-store", signal: AbortSignal.timeout(timeout) } as const;
}

function change(response: { status: number; data: unknown }): PolicyChange {
  if (response.status >= 300) throw new Error("Unexpected policy response");
  return response.data as PolicyChange;
}

async function changePage(unit: string, params: ListPolicyChangesParams) {
  const response = await listPolicyChanges(params, options(unit));
  if (response.status !== 200) throw new Error("Policy changes unavailable");
  return response.data.items;
}

export const settingsApi: SettingsRepository = {
  async policies(unit) {
    const response = await listPolicies({ limit: 200 }, options(unit));
    if (response.status !== 200) throw new Error("Policies unavailable");
    return response.data.items;
  },
  async changes(unit) {
    // Proposals are read on their own, so history can never push one out of reach.
    // One proposal per key keeps them within a single page.
    const [pending, latest] = await Promise.all([
      changePage(unit, { status: "proposed", limit: 200 }),
      changePage(unit, { limit: 50 }),
    ]);
    return [...pending, ...latest.filter((c) => c.status !== "proposed")];
  },
  async people(unit) {
    return Object.fromEntries(await memberNames(unit));
  },
  async propose(unit, body, key) {
    return change(await createPolicyChange(body, options(unit, key)));
  },
  async approve(unit, id) {
    return change(await approvePolicyChange(id, {}, options(unit)));
  },
  async reject(unit, id, note) {
    return change(await rejectPolicyChange(id, { note }, options(unit)));
  },
  async withdraw(unit, id) {
    return change(await withdrawPolicyChange(id, options(unit)));
  },
  async numbering(unit) {
    const response = await listNumberSeries({ limit: 200 }, options(unit));
    if (response.status !== 200) throw new Error("Number series unavailable");
    return response.data.items;
  },
  async renumber(unit, series, body) {
    const { headers, ...rest } = options(unit);
    const response = await updateNumberSeries(series.id, body, {
      ...rest,
      headers: { ...headers, "If-Match": `"${series.version}"` },
    });
    if (response.status !== 200) throw new Error("Number series not saved");
    return response.data;
  },
  async fields(unit, entity) {
    // shortcut: the first 200 fields; 30 may be in use, page further once a school has archived 170.
    const response = await listCustomFields({ entity, limit: 200 }, options(unit));
    if (response.status !== 200) throw new Error("Custom fields unavailable");
    return response.data.items;
  },
  async addField(unit, body, key) {
    const response = await createCustomField(body, options(unit, key));
    if (response.status !== 201) throw new Error("Custom field not added");
    return response.data;
  },
  async editField(unit, field, body) {
    const { headers, ...rest } = options(unit);
    const response = await updateCustomField(field.id, body, {
      ...rest,
      headers: { ...headers, "If-Match": `"${field.version}"` },
    });
    if (response.status !== 200) throw new Error("Custom field not saved");
    return response.data;
  },
  async archiveField(unit, field) {
    const response = await archiveCustomField(field.id, options(unit));
    if (response.status !== 200) throw new Error("Custom field not archived");
    return response.data;
  },
};
