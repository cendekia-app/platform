import type { Account, Invitation } from "@cendekia/api-client/auth";
import type { StaffSummary } from "@cendekia/api-client/people";

import type { Repositories } from "~/api/repositories";

type Identity = Repositories["identity"];

const account = (id: string, change: Partial<Account> = {}): Account => ({
  id,
  kind: "staff",
  status: "active",
  createdAt: "2026-07-01T02:00:00Z",
  mfaEnrolled: true,
  version: 1,
  ...change,
});

const invitation = (id: string, staffId: string, change: Partial<Invitation> = {}): Invitation => ({
  id,
  staffId,
  maskedEmail: "r***@example.invalid",
  roles: ["homeroom_teacher"],
  purpose: "new_account",
  status: "pending",
  invitedBy: "demo-self",
  createdAt: "2026-12-07T02:00:00Z",
  expiresAt: "2026-12-14T02:00:00Z",
  version: 1,
  ...change,
});

/** Synthetic staff accounts and invitations beside the demo members, kept in memory for the visit. */
export function createDemoStaffAccounts(
  now: () => Date,
  newId: () => string,
): Pick<Identity, "accounts" | "invitations" | "staff" | "change"> {
  let accounts = [
    account("demo-self"),
    account("demo-operator"),
    account("demo-treasurer"),
    account("demo-teller", { mfaEnrolled: false }),
    account("demo-homeroom"),
    account("demo-left", { staffId: "staff-left", status: "deactivated" }),
  ];
  let invitations = [
    invitation("invite-1", "staff-rani"),
    invitation("invite-2", "staff-bagas", {
      maskedEmail: "b***@example.invalid",
      roles: ["teller"],
      status: "expired",
    }),
  ];
  const staff = [
    ["staff-rani", "Rani Kartika"],
    ["staff-bagas", "Bagas Permana"],
    ["staff-left", "Lukman Hadi"],
    ["staff-maya", "Maya Anjani"],
    ["staff-irfan", "Irfan Maulana"],
  ].map(([id, fullName]) => ({ id, fullName, positions: ["teacher"] }) as unknown as StaffSummary);
  const week = () => new Date(now().getTime() + 7 * 86_400_000).toISOString();
  return {
    accounts: () => Promise.resolve(accounts),
    invitations: () => Promise.resolve(invitations),
    staff: () => Promise.resolve(staff),
    change: async (_unit, change) => {
      const patch = <T extends { id: string; version: number }>(rows: T[], next: Partial<T>) =>
        rows.map((row) =>
          "id" in change && row.id === change.id
            ? { ...row, ...next, version: row.version + 1 }
            : row,
        );
      switch (change.action) {
        case "invite":
          invitations = [
            invitation(newId(), change.body.staffId, {
              maskedEmail: change.body.email.replace(/^(.).*@/, "$1***@"),
              roles: change.body.roles,
              expiresAt: week(),
            }),
            ...invitations,
          ];
          break;
        case "resend":
          invitations = patch(invitations, { status: "pending", expiresAt: week() });
          break;
        case "revoke":
          invitations = patch(invitations, { status: "revoked" });
          break;
        case "reset":
          accounts = patch(accounts, { mfaEnrolled: false });
          break;
        case "disable":
          accounts = patch(accounts, { status: "deactivated" });
          break;
        case "enable":
          accounts = patch(accounts, { status: "active" });
          break;
      }
    },
  };
}
