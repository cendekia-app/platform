import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useState } from "react";
import { toast } from "sonner";

import { useActiveUnit } from "~/hooks";
import { env } from "~/lib/env";

import { useMembers, useMembershipChanges } from "../hooks/use-members";
import type { Member } from "../model/access-repository";
import { membershipRefusal, type MembershipRefusal } from "../model/refusal";
import { grantableRoles, type MemberRole } from "../model/roles";
import type { StaffRights } from "../model/staff-access";
import { MemberList } from "./member-list";
import { RevokeDialog } from "./revoke-dialog";
import { RoleHierarchy } from "./role-hierarchy";
import { RoleSheet } from "./role-sheet";
import { StaffAccounts } from "./staff-accounts";

type Props = {
  rights?: StaffRights;
  /** The caller's roles in this unit; they decide which roles the picker offers. */
  callerRoles: readonly string[];
  /** Whether the caller holds the write permission; without it the list has no actions (spec 0005 FR-027). */
  canWrite: boolean;
};

const name = (member: Member) => member.name ?? m.access_unnamed();

type Open = { kind: "roles"; accountId: string } | { kind: "revoke"; accountId: string } | null;

function StaffPanel({ rights, callerRoles }: Pick<Props, "rights" | "callerRoles">) {
  const members = useMembers();
  const [unit] = useActiveUnit();
  if (
    !rights ||
    !unit ||
    !members.isSuccess ||
    // Accounts live with the identity provider; the demo keeps synthetic ones.
    !(env.VITE_CLERK_PUBLISHABLE_KEY || env.VITE_API_MOCK)
  )
    return null;
  return (
    <StaffAccounts
      rights={rights}
      key={unit}
      unit={unit}
      members={members.data.members}
      self={members.data.selfId}
      roles={callerRoles}
    />
  );
}
/** "Pengguna dan peran": who holds which role in the unit, the role hierarchy, and changing or revoking access. */
export function UsersPage({ callerRoles, canWrite, rights }: Props) {
  const members = useMembers();
  const { changeRoles, revoke } = useMembershipChanges();
  const [open, setOpen] = useState<Open>(null);
  const [refusal, setRefusal] = useState<MembershipRefusal | null>(null);
  const grantable = canWrite ? grantableRoles(callerRoles) : [];
  const list = members.data?.members ?? [];
  const target = open ? list.find((member) => member.accountId === open.accountId) : undefined;

  const close = () => {
    setOpen(null);
    setRefusal(null);
  };
  const save = (member: Member, roles: MemberRole[]) =>
    changeRoles.mutate(
      { member, roles },
      {
        onSuccess: () => {
          toast.success(m.access_saved({ name: name(member) }));
          close();
        },
        onError: (error) => setRefusal(membershipRefusal(error)),
      },
    );
  const take = (member: Member) =>
    revoke.mutate(member, {
      onSuccess: () => {
        toast.success(m.access_revoked({ name: name(member) }));
        close();
      },
      onError: (error) => setRefusal(membershipRefusal(error)),
    });

  return (
    <Page>
      <PageHeader title={m.access_users_title()} />
      <Block className="grid gap-4 @4xl:grid-cols-[minmax(0,1fr)_22rem] @4xl:items-start">
        <div className="grid min-w-0 gap-4 @4xl:order-1">
          {members.isPending ? (
            <Card>
              <ListLoading columns={3} />
            </Card>
          ) : members.isError ? (
            <Card>
              <ListError onRetry={() => void members.refetch()} />
            </Card>
          ) : list.length === 0 ? (
            <Card>
              <EmptyState title={m.access_empty_title()} description={m.access_empty_body()} />
            </Card>
          ) : (
            <MemberList
              members={list}
              selfId={members.data.selfId}
              grantable={grantable}
              onChange={(member) => setOpen({ kind: "roles", accountId: member.accountId })}
              onRevoke={(member) => setOpen({ kind: "revoke", accountId: member.accountId })}
            />
          )}
          <StaffPanel rights={rights} callerRoles={callerRoles} />
        </div>
        <div className="@4xl:order-2">
          <RoleHierarchy />
        </div>
      </Block>
      {target && open?.kind === "roles" && (
        <RoleSheet
          key={target.accountId}
          member={target}
          grantable={grantable}
          saving={changeRoles.isPending}
          refusal={refusal}
          onSave={(roles) => save(target, roles)}
          onClose={close}
        />
      )}
      {target && open?.kind === "revoke" && (
        <RevokeDialog
          member={target}
          revoking={revoke.isPending}
          refusal={refusal}
          onConfirm={() => take(target)}
          onClose={close}
        />
      )}
    </Page>
  );
}
