import {
  listInvitations,
  listAccounts,
  createInvitation,
  resetAccountSignIn,
  revokeInvitation,
  resendInvitation,
  deactivateAccount,
  reactivateAccount,
  type CreateInvitationRequest,
} from "@cendekia/api-client/auth";
import { listStaff } from "@cendekia/api-client/people";

import { allPages } from "~/api/all-pages";

const scope = (unit: string) => ({ headers: { "X-Unit-ID": unit } });
export type Change =
  | { action: "invite"; body: CreateInvitationRequest }
  | { action: "reset"; id: string; newEmail?: string; version: number }
  | { action: "enable" | "disable" | "resend" | "revoke"; id: string; version: number };

export const staffApi = {
  accounts: (unit: string) =>
    allPages(async (cursor) => {
      const response = await listAccounts({ cursor, limit: 100 }, scope(unit));
      if (response.status !== 200) throw new Error("Accounts unavailable");
      return response.data;
    }),
  invitations: (unit: string) =>
    allPages(async (cursor) => {
      const response = await listInvitations({ cursor, limit: 100 }, scope(unit));
      if (response.status !== 200) throw new Error("Invitations unavailable");
      return response.data;
    }),
  staff: (unit: string) =>
    allPages(async (cursor) => {
      const response = await listStaff({ cursor, limit: 100, includeEnded: false }, scope(unit));
      if (response.status !== 200) throw new Error("Assignments unavailable");
      return response.data;
    }),
  async change(unit: string, change: Change, key: string) {
    const headers: Record<string, string> = { ...scope(unit).headers, "Idempotency-Key": key };
    if ("version" in change) headers["If-Match"] = '"' + change.version + '"';
    const options = { headers };
    switch (change.action) {
      case "invite":
        await createInvitation(change.body, options);
        break;
      case "enable":
        await reactivateAccount(change.id, options);
        break;
      case "disable":
        await deactivateAccount(change.id, options);
        break;
      case "resend":
        await resendInvitation(change.id, options);
        break;
      case "revoke":
        await revokeInvitation(change.id, options);
        break;
      case "reset":
        await resetAccountSignIn(
          change.id,
          change.newEmail ? { newEmail: change.newEmail } : {},
          options,
        );
        break;
    }
  },
};
