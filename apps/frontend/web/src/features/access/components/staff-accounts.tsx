import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import {
  KeyIcon,
  PaperPlaneTiltIcon,
  ProhibitIcon,
  UserCheckIcon,
  UserPlusIcon,
  XCircleIcon,
} from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import { useRepositories } from "~/providers/repositories";

import type { Member } from "../model/access-repository";
import { grantableRoles, roleInfo, sortRoles } from "../model/roles";
import {
  eligible,
  staffChanges,
  type StaffChange,
  type StaffChangeKind,
  type StaffRights,
} from "../model/staff-access";
import { InviteStaff } from "./invite-staff";
import { PersonRow } from "./person-row";
import { StaffChangeDialog } from "./staff-change-dialog";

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
  return { accounts, invitations, staff };
}

/** Who among the staff can sign in, who has been invited and not yet answered, and inviting the next person. */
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
  const { accounts, invitations, staff } = useStaffData(unit, rights);
  const [inviting, setInviting] = useState(false);
  const [change, setChange] = useState<StaffChange>();
  if (!rights.accountsAllowed && !rights.invitesAllowed) return null;

  const nameOf = (staffId: string | undefined, accountId?: string) =>
    members.find((member) => member.accountId === accountId)?.name ??
    staff.data?.find((person) => person.id === staffId)?.fullName;
  const grantable = grantableRoles(roles);
  const canInvite =
    grantable.length > 0 && accounts.isSuccess && invitations.isSuccess && staff.isSuccess;
  const open = (invitations.data ?? []).filter(
    ({ status }) => status === "pending" || status === "expired",
  );
  const queries = [accounts, invitations, staff];
  const failed = queries.filter((query) => query.isError);
  const loading = queries.some((query) => query.isLoading);
  return (
    <>
      <Card>
        <CardHeader
          title={m.entry_staff()}
          actions={
            canInvite && (
              <Button onClick={() => setInviting(true)}>
                <UserPlusIcon aria-hidden />
                {m.entry_invite()}
              </Button>
            )
          }
        />
        {failed.length > 0 ? (
          <ListError onRetry={() => failed.forEach((query) => void query.refetch())} />
        ) : loading ? (
          <ListLoading rows={4} columns={2} />
        ) : (
          <>
            <Invitations open={open} rights={rights} nameOf={nameOf} onChange={setChange} />
            {rights.accountsAllowed && (
              <Accounts
                title={open.length > 0 ? m.entry_accounts() : undefined}
                accounts={accounts.data}
                rights={rights}
                self={self}
                members={members}
                nameOf={nameOf}
                onChange={setChange}
              />
            )}
          </>
        )}
      </Card>
      {inviting && canInvite && (
        <InviteStaff
          unit={unit}
          people={staff.data.filter((person) => eligible(person, accounts.data, invitations.data))}
          roles={grantable}
          onClose={() => setInviting(false)}
        />
      )}
      {change && (
        <StaffChangeDialog
          key={change.kind + change.id}
          unit={unit}
          change={change}
          onClose={() => setChange(undefined)}
        />
      )}
    </>
  );
}

type NameOf = (staffId: string | undefined, accountId?: string) => string | undefined;
type StaffData = ReturnType<typeof useStaffData>;

function Invitations({
  open,
  rights,
  nameOf,
  onChange,
}: {
  open: NonNullable<StaffData["invitations"]["data"]>;
  rights: StaffRights;
  nameOf: NameOf;
  onChange: (change: StaffChange) => void;
}) {
  if (open.length === 0) return null;
  return (
    <Section title={m.entry_invitations()}>
      {open.map((invitation) => {
        const name = nameOf(invitation.staffId) ?? invitation.maskedEmail;
        const pending = invitation.status === "pending";
        return (
          <Person
            key={invitation.id}
            name={name}
            note={[
              name !== invitation.maskedEmail && invitation.maskedEmail,
              sortRoles(invitation.roles)
                .map((role) => roleInfo(role)?.name() ?? role)
                .join(", "),
              pending &&
                m.entry_valid_until({
                  date: formatDate(new Date(invitation.expiresAt), { month: "short" }),
                }),
            ]}
            badge={
              <Badge tone={pending ? "info" : "warning"}>
                {pending ? m.entry_pending() : m.entry_timeout()}
              </Badge>
            }
            kinds={[
              ...(rights.resend ? (["resend"] as const) : []),
              ...(pending && rights.revoke ? (["revoke"] as const) : []),
            ]}
            onPick={(kind) =>
              onChange({ kind, name, id: invitation.id, version: invitation.version })
            }
          />
        );
      })}
    </Section>
  );
}

function Accounts({
  title,
  accounts,
  rights,
  self,
  members,
  nameOf,
  onChange,
}: {
  title?: string;
  accounts: StaffData["accounts"]["data"];
  rights: StaffRights;
  self: string | null;
  members: Member[];
  nameOf: NameOf;
  onChange: (change: StaffChange) => void;
}) {
  const people = (accounts ?? []).filter((account) => account.kind === "staff");
  return (
    <Section title={title}>
      {people.map((account) => {
        const name = nameOf(account.staffId, account.id) ?? m.access_unnamed();
        const active = account.status === "active";
        return (
          <Person
            key={account.id}
            name={name}
            note={[
              account.id === self && m.access_you(),
              account.mfaEnrolled === false && m.entry_no_second_step(),
            ]}
            badge={
              <Badge tone={active ? "success" : "neutral"}>
                {active ? m.entry_active() : m.entry_inactive()}
              </Badge>
            }
            kinds={staffChanges(account, rights, self, members)}
            onPick={(kind) => onChange({ kind, name, id: account.id, version: account.version })}
          />
        );
      })}
      {people.length === 0 && (
        <li>
          <EmptyState className="py-8" title={m.entry_no_accounts()} />
        </li>
      )}
    </Section>
  );
}

function Section({ title, children }: { title?: string; children: ReactNode }) {
  return (
    <section>
      {title && (
        <h3 className="border-b px-5 pt-3 pb-2 text-xs font-medium text-muted-foreground">
          {title}
        </h3>
      )}
      <ul className="p-1.5">{children}</ul>
    </section>
  );
}

const items: Record<StaffChangeKind, { label: () => string; icon: ReactNode }> = {
  resend: { label: m.entry_resend, icon: <PaperPlaneTiltIcon aria-hidden /> },
  revoke: { label: m.entry_revoke, icon: <XCircleIcon aria-hidden /> },
  reset: { label: m.entry_reset, icon: <KeyIcon aria-hidden /> },
  disable: { label: m.entry_disable, icon: <ProhibitIcon aria-hidden /> },
  enable: { label: m.entry_enable, icon: <UserCheckIcon aria-hidden /> },
};

function Person({
  name,
  note,
  badge,
  kinds,
  onPick,
}: {
  name: string;
  note: (string | false)[];
  badge: ReactNode;
  kinds: StaffChangeKind[];
  onPick: (kind: StaffChangeKind) => void;
}) {
  return (
    <PersonRow
      name={name}
      detail={note
        .filter((line) => line !== false)
        .map((line) => (
          <span key={line} className="block text-xs wrap-anywhere text-muted-foreground">
            {line}
          </span>
        ))}
      badge={badge}
      menuLabel={m.entry_manage({ name })}
      actions={kinds.map((kind) => ({
        key: kind,
        label: items[kind].label(),
        icon: items[kind].icon,
        grave: kind === "disable" || kind === "revoke",
        onSelect: () => onPick(kind),
      }))}
    />
  );
}
