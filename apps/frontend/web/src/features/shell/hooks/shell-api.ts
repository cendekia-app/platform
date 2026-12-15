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

/**
 * The shell repository on the API. The operations it needs (spec 0004's units of the person, 0005 `getMyAccess`,
 * 0006 `listUnitEntitlements` and `listUnitFlags`) are not served yet, so until they are it reports no unit or person
 * and only the pages the app had before the shell, never more than it knows.
 */
export const shellApi: ShellRepository = {
  getWorkspace: () =>
    Promise.resolve({ foundation: null, units: [], acrossUnits: false, person: null, trial: null }),
  getContext: () => Promise.resolve(pagesBeforeTheShell),
  // Notices and the assistant have no operation yet: the bell is empty and the assistant offers nothing to start from.
  getNotices: () => Promise.resolve([]),
  markNoticesRead: () => Promise.resolve(),
  getAssistant: () => Promise.resolve({ suggestions: [] }),
  getCounts: () => Promise.resolve({}),
  // No operation delivers a proposal or an access request yet, so locked systems offer none.
  requestSystem: null,
};
