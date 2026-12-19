import {
  listMemberships,
  revokeMembership,
  updateMembership,
  type Membership,
} from "@cendekia/api-client/access";
import { getMyAccount } from "@cendekia/api-client/auth";

import type { AccessRepository, Member } from "../model/access-repository";
import { sortRoles } from "../model/roles";

const unitHeader = (unitId: string | null): Record<string, string> =>
  unitId ? { "X-Unit-ID": unitId } : {};
/** The version precondition of a change, quoted as the API expects (spec 0005 AC-010). */
const ifMatch = (version: number): Record<string, string> => ({ "If-Match": `"${version}"` });

function toMember(membership: Membership): Member {
  return {
    accountId: membership.accountId,
    name: membership.displayName ?? null,
    roles: sortRoles(membership.roles),
    readOnly: membership.readOnly,
    active: membership.accountStatus === "active",
    version: membership.version,
  };
}

/** The access repository on the access API. apiFetch throws ApiError for any non-2xx status. */
export const accessApi: AccessRepository = {
  async listMembers(unitId) {
    const [page, me] = await Promise.all([
      listMemberships({ status: "active", limit: 200 }, { headers: unitHeader(unitId) }),
      getMyAccount(),
    ]);
    if (page.status !== 200 || me.status !== 200) throw new Error("Unexpected status");
    // Without a linked account the caller's own row could not be told apart, so the list is not shown.
    if (!me.data.account) throw new Error("No account linked to the caller");
    return { members: page.data.items.map(toMember), selfId: me.data.account.id };
  },
  async changeRoles(accountId, roles, version, unitId) {
    const res = await updateMembership(
      accountId,
      {
        roles: roles.filter(
          (role) => role !== "foundation_board" && role !== "guardian" && role !== "console_staff",
        ),
      },
      { headers: { ...ifMatch(version), ...unitHeader(unitId) } },
    );
    if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
    return toMember(res.data);
  },
  async revoke(accountId, version, unitId) {
    const res = await revokeMembership(accountId, {
      headers: { ...ifMatch(version), ...unitHeader(unitId) },
    });
    if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
  },
};
