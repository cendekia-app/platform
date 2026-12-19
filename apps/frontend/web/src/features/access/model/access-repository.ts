import type { MemberRole } from "./roles";

/** One member of the unit as the list shows them. */
export type Member = {
  accountId: string;
  /** From people; null for an account without a staff record. */
  name: string | null;
  roles: MemberRole[];
  /** The membership only reads (spec 0005 BR-003). */
  readOnly: boolean;
  /** The account is not deactivated. */
  active: boolean;
  /** Sent back as the If-Match precondition of a change (FR-012). */
  version: number;
};

/** The unit's active members and which of them is the caller. */
export type MemberList = { members: Member[]; selfId: string | null };

/** The access repository port (spec 0005 `listMemberships`, `updateMembership`, `revokeMembership`). */
export interface AccessRepository {
  listMembers(unitId: string | null): Promise<MemberList>;
  /** Replaces the member's roles; refuses with a problem when the version is stale (412). */
  changeRoles(
    accountId: string,
    roles: MemberRole[],
    version: number,
    unitId: string | null,
  ): Promise<Member>;
  revoke(accountId: string, version: number, unitId: string | null): Promise<void>;
}
