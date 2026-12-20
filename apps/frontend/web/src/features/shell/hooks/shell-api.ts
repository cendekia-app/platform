import { ApiError } from "@cendekia/api-client";
import { getMyAccess } from "@cendekia/api-client/access";
import { listUnitEntitlements } from "@cendekia/api-client/entitlement";

import type { NavigationContext } from "../model/navigation";
import type { ShellRepository } from "../model/shell-repository";

/**
 * What the API adapter vouches for until the shell's operations are served: only Setoran Kelas, the one module page
 * the app offered before the shell. Before the shell that page always rendered and the backend decided every request
 * (tenant by RLS, entitlement and permission by the API), and it still does. Nothing else opens until the real
 * context arrives, so the shell never shows more than the app showed before.
 */
const pagesBeforeTheShell: NavigationContext = {
  entitlements: [{ module: "finance", state: "active", parts: ["savings"] }],
  flags: [],
  access: {
    roles: [],
    readOnly: false,
    permissions: [{ key: "finance.deposit.create", relation: "all" }],
  },
};

export const shellApi: ShellRepository = {
  getWorkspace: () =>
    Promise.resolve({ foundation: null, units: [], acrossUnits: false, person: null, trial: null }),
  async getContext(unit) {
    if (!unit) return pagesBeforeTheShell;
    try {
      const response = await getMyAccess({ headers: { "X-Unit-ID": unit } });
      if (response.status !== 200 || response.data.unitId !== unit)
        throw new Error("Unexpected access response");
      const result = await listUnitEntitlements(
        { limit: 100 },
        { headers: { "X-Unit-ID": unit } },
      ).catch(() => null);
      if (result?.status !== 200) return pagesBeforeTheShell;
      return { flags: [], entitlements: result.data.items, access: response.data };
    } catch (error) {
      // The local deposit page predates the access endpoint. Never infer custody grants.
      if (error instanceof ApiError && error.status === 501) return pagesBeforeTheShell;
      throw error;
    }
  },
  // Notices and the assistant have no operation yet: the bell is empty and the assistant offers nothing to start from.
  getNotices: () => Promise.resolve([]),
  markNoticesRead: () => Promise.resolve(),
  getAssistant: () => Promise.resolve({ suggestions: [] }),
  getCounts: () => Promise.resolve({}),
  // No operation delivers a proposal or an access request yet, so locked systems offer none.
  requestSystem: null,
};
