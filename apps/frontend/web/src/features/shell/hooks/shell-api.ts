import type { ShellRepository } from "../model/shell-repository";

/**
 * The shell repository on the API. The operations it needs (spec 0004's units of the person, 0005 `getMyAccess`,
 * 0006 `listUnitEntitlements` and `listUnitFlags`) are not served yet, so until they are it reports no unit, module
 * or permission: the shell then shows only what needs none and refuses every module page, never more than it knows.
 */
export const shellApi: ShellRepository = {
  getWorkspace: () =>
    Promise.resolve({ foundation: null, units: [], acrossUnits: false, person: null }),
  getContext: () =>
    Promise.resolve({
      entitlements: [],
      flags: [],
      access: { roles: [], readOnly: false, permissions: [] },
    }),
};
