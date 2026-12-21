import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import type { Repositories } from "~/api/repositories";
import { Block } from "~/components/page/page";
import { useRepositories } from "~/providers/repositories";

import type { Member } from "../model/access-repository";
import { grantableRoles } from "../model/roles";
import { eligible, protectedAccount } from "../model/staff-access";

const statusLabel = {
  expired: m.entry_timeout,
  pending: m.entry_pending,
  revoked: m.entry_revoked,
  accepted: m.entry_accepted,
};
const actions = {
  invite: m.entry_invite,
  enable: m.entry_enable,
  disable: m.entry_disable,
  reset: m.entry_reset,
  resend: m.entry_resend,
  revoke: m.entry_revoke,
};
const control = "border-input bg-background min-h-11 w-full rounded-md border px-3";
type Change = Parameters<Repositories["identity"]["change"]>[1];
export type StaffRights = {
  accountsAllowed: boolean;
  invitesAllowed: boolean;
  invite: boolean;
  reset: boolean;
  enable: boolean;
  disable: boolean;
  resend: boolean;
  revoke: boolean;
};
function emailOf(fields: FormData) {
  const email = fields.get("email");
  return typeof email === "string" ? email.trim() : "";
}

function useStaffData(unit: string, { accountsAllowed, invitesAllowed, invite }: StaffRights) {
  const { identity } = useRepositories();
  const key = ["access", "staff", unit];
  const accounts = useQuery({
    queryKey: [...key, "accounts"],
    queryFn: () => identity.accounts(unit),
    enabled: accountsAllowed,
  });
  const invitations = useQuery({
    queryKey: [...key, "invitations"],
    queryFn: () => identity.invitations(unit),
    enabled: invitesAllowed,
  });
  const staff = useQuery({
    queryKey: [...key, "assignments"],
    queryFn: () => identity.staff(unit),
    enabled: invite && accountsAllowed && invitesAllowed,
  });
  return { accounts, invitations, staff, key };
}
type StaffData = ReturnType<typeof useStaffData>;
type Actions = { rights: StaffRights; confirm: (change: Change, target: string) => void };
function InviteForm({
  accounts,
  invitations,
  staff,
  roles,
  confirm,
}: Omit<StaffData, "key"> & Pick<Actions, "confirm"> & { roles: readonly string[] }) {
  if (!accounts.isSuccess || !invitations.isSuccess || !staff.isSuccess) return null;
  const available = staff.data.filter((person) =>
    eligible(person, accounts.data, invitations.data),
  );
  const allowed = grantableRoles(roles).filter(
    (role) => role !== "foundation_board" && role !== "guardian" && role !== "console_staff",
  );
  if (!allowed.length) return null;
  return (
    <form
      className="grid items-end gap-3 @3xl:grid-cols-2"
      onSubmit={(event) => {
        event.preventDefault();
        const fields = new FormData(event.currentTarget);
        const person = available.find((item) => item.id === fields.get("staff"));
        const email = emailOf(fields);
        const role = allowed.find((item) => item === fields.get("role"));
        if (person && role && email)
          confirm(
            { action: "invite", body: { staffId: person.id, email, roles: [role] } },
            [person.fullName, email, m[`role_${role}` as const]()].join(" · "),
          );
      }}
    >
      <label>
        {m.entry_assignment()}
        <select className={control} name="staff" required>
          <option value="">{available.length ? m.entry_select() : m.entry_none()}</option>
          {available.map((person) => (
            <option key={person.id} value={person.id}>
              {person.fullName}
            </option>
          ))}
        </select>
      </label>
      <label>
        {m.entry_email()}
        <input className={control} required name="email" type="email" maxLength={254} />
      </label>
      <label>
        {m.entry_role()}
        <select className={control} name="role">
          {allowed.map((role) => (
            <option key={role} value={role}>
              {m[`role_${role}` as const]()}
            </option>
          ))}
        </select>
      </label>
      <Button type="submit" disabled={!available.length}>
        {m.entry_invite()}
      </Button>
    </form>
  );
}
function InvitationList({
  invitations,
  rights: { resend, revoke },
  confirm,
}: Pick<StaffData, "invitations"> & Actions) {
  return (
    <>
      {invitations.data?.length === 0 && (
        <p>
          {m.entry_invitation()} · {m.entry_none()}
        </p>
      )}
      {invitations.data?.map((item) => (
        <div className="flex flex-wrap items-center gap-2 border-t pt-3" key={item.id}>
          <span className="min-w-0 flex-1 break-words">
            {item.maskedEmail} · {statusLabel[item.status]()}
          </span>
          {(item.status === "pending" || item.status === "expired") && (
            <>
              {resend && (
                <Button
                  variant="secondary"
                  onClick={() =>
                    confirm(
                      { action: "resend", id: item.id, version: item.version },
                      item.maskedEmail,
                    )
                  }
                >
                  {m.entry_resend()}
                </Button>
              )}
              {item.status === "pending" && revoke && (
                <Button
                  variant="secondary"
                  onClick={() =>
                    confirm(
                      { action: "revoke", id: item.id, version: item.version },
                      item.maskedEmail,
                    )
                  }
                >
                  {m.entry_revoke()}
                </Button>
              )}
            </>
          )}
        </div>
      ))}
    </>
  );
}
function accountName(
  account: { id: string; staffId?: string },
  members: Member[],
  staff: StaffData["staff"],
) {
  return (
    members.find((member) => member.accountId === account.id)?.name ??
    staff.data?.find((person) => person.id === account.staffId)?.fullName ??
    [m.access_unnamed(), account.staffId ?? account.id].join(" · ")
  );
}
function canApply(change: Change, rights: StaffRights, self: string | null, members: Member[]) {
  if (!rights[change.action]) return false;
  if (change.action === "disable") return !protectedAccount(change.id, self, members);
  if (change.action === "reset" || change.action === "enable") return !!self && self !== change.id;
  return true;
}
function AccountList({
  accounts,
  staff,
  rights: { reset, enable, disable },
  members,
  self,
  confirm,
}: Pick<StaffData, "accounts" | "staff"> & Actions & { members: Member[]; self: string | null }) {
  return (
    <>
      {accounts.data?.length === 0 && <p>{m.entry_none()}</p>}
      {accounts.data?.map((account) => {
        const name = accountName(account, members, staff);
        if (account.kind !== "staff") return null;
        const active = account.status === "active";
        const target = { id: account.id, version: account.version };
        return (
          <div className="grid gap-2 border-t pt-3" key={account.id}>
            <p>
              {name} · {active ? m.entry_active() : m.entry_inactive()}
            </p>
            {self && self !== account.id && (
              <>
                {active && reset && (
                  <form
                    className="flex flex-wrap items-end gap-2"
                    onSubmit={(event) => {
                      event.preventDefault();
                      const newEmail = emailOf(new FormData(event.currentTarget));
                      confirm(
                        { ...target, action: "reset", newEmail },
                        [name, newEmail].filter(Boolean).join(" · "),
                      );
                    }}
                  >
                    <label>
                      {m.entry_new_email()}
                      <input className={control} name="email" type="email" maxLength={254} />
                    </label>
                    <Button variant="secondary" type="submit">
                      {m.entry_reset()}
                    </Button>
                  </form>
                )}
                {(active ? disable && !protectedAccount(account.id, self, members) : enable) && (
                  <Button
                    className="justify-self-start"
                    variant="secondary"
                    onClick={() =>
                      confirm({ ...target, action: active ? "disable" : "enable" }, name)
                    }
                  >
                    {active ? m.entry_disable() : m.entry_enable()}
                  </Button>
                )}
              </>
            )}
          </div>
        );
      })}
    </>
  );
}
export function StaffAccounts({
  unit,
  self,
  members,
  roles,
  rights,
}: {
  rights: StaffRights;
  unit: string;
  self: string | null;
  members: Member[];
  roles: readonly string[];
}) {
  const { identity } = useRepositories();
  const client = useQueryClient();
  const { accountsAllowed, invitesAllowed, invite } = rights;
  const { accounts, invitations, staff, key } = useStaffData(unit, rights);
  const [pending, setPending] = useState<{ change: Change; target: string; key: string } | null>(
    null,
  );
  const [failed, setFailed] = useState(false);
  const [busy, setBusy] = useState(false);
  if (!accountsAllowed && !invitesAllowed) return null;
  function confirm(change: Change, target: string) {
    setFailed(false);
    setPending({ change, target, key: crypto.randomUUID() });
  }
  const allowed = pending && canApply(pending.change, rights, self, members);
  async function apply() {
    if (!pending || !allowed || busy) return;
    setBusy(true);
    try {
      await identity.change(unit, pending.change, pending.key);
      setPending(null);
      toast.success(m.entry_sent());
      await Promise.all([
        client.invalidateQueries({ queryKey: key }),
        client.invalidateQueries({ queryKey: ["access", "members", unit] }),
      ]);
    } catch {
      setFailed(true);
    } finally {
      setBusy(false);
    }
  }
  const errors = [accounts, invitations, staff].filter((query) => query.isError);
  return (
    <Block>
      <Card className="grid gap-4 p-4">
        <h2 className="font-semibold">{m.entry_staff()}</h2>
        {pending ? (
          <div className="grid gap-3">
            <p className="break-words">
              {actions[pending.change.action]()} · {pending.target}
            </p>
            {failed && <p role="alert">{m.entry_failure()}</p>}
            <div className="flex flex-wrap gap-2">
              <Button disabled={busy || !allowed} onClick={() => void apply()}>
                {m.entry_confirm()}
              </Button>
              <Button disabled={busy} variant="secondary" onClick={() => setPending(null)}>
                {m.entry_cancel()}
              </Button>
            </div>
          </div>
        ) : (
          <>
            {errors.length > 0 && (
              <div role="alert">
                {m.entry_unavailable()}{" "}
                <Button
                  variant="secondary"
                  onClick={() => errors.forEach((query) => void query.refetch())}
                >
                  {m.list_retry()}
                </Button>
              </div>
            )}
            {(staff.isLoading || accounts.isLoading || invitations.isLoading) && (
              <output>{m.entry_wait()}</output>
            )}
            {invite && (
              <InviteForm
                accounts={accounts}
                invitations={invitations}
                staff={staff}
                roles={roles}
                confirm={confirm}
              />
            )}
            {invitesAllowed && (
              <InvitationList invitations={invitations} rights={rights} confirm={confirm} />
            )}
            {accountsAllowed && (
              <AccountList
                accounts={accounts}
                staff={staff}
                rights={rights}
                members={members}
                self={self}
                confirm={confirm}
              />
            )}
          </>
        )}
      </Card>
    </Block>
  );
}
