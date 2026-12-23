import { listAccounts } from "@cendekia/api-client/auth";
import { listStaff } from "@cendekia/api-client/people";
import {
  approvePolicyChange,
  createPolicyChange,
  listPolicies,
  listPolicyChanges,
  rejectPolicyChange,
  withdrawPolicyChange,
  type ListPolicyChangesParams,
} from "@cendekia/api-client/setting";

import { allPages } from "~/api/all-pages";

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
    const [accounts, staff] = await Promise.all([
      allPages(async (cursor) => {
        const response = await listAccounts({ cursor, limit: 100 }, options(unit));
        if (response.status !== 200) throw new Error("Accounts unavailable");
        return response.data;
      }),
      allPages(async (cursor) => {
        const response = await listStaff({ cursor, limit: 100, includeEnded: true }, options(unit));
        if (response.status !== 200) throw new Error("Staff unavailable");
        return response.data;
      }),
    ]);
    const names = new Map(staff.map((s) => [s.id, s.fullName]));
    return Object.fromEntries(
      accounts.flatMap((a) => {
        const name = a.staffId && names.get(a.staffId);
        return name ? [[a.id, name]] : [];
      }),
    );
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
  numbering: () => Promise.resolve(null),
};
