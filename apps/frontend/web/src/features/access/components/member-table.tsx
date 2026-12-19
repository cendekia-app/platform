import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Cell, Table, type Column } from "@cendekia/ui/components/table";

import type { Member } from "../model/access-repository";
import { canChangeRoles, canRevoke, roleInfo, sortRoles, type MemberRole } from "../model/roles";

type Props = {
  members: readonly Member[];
  selfId: string | null;
  /** The roles the caller may give; empty hides every action (spec 0005 FR-027). */
  grantable: readonly MemberRole[];
  onChange: (member: Member) => void;
  onRevoke: (member: Member) => void;
};

/** The unit's members: name, roles, account state and, for rows the caller may touch, the two actions. */
export function MemberTable({ members, selfId, grantable, onChange, onRevoke }: Props) {
  const writes = grantable.length > 0;
  const columns: Column[] = [
    { key: "name", label: m.access_col_name() },
    { key: "roles", label: m.access_col_roles() },
    { key: "state", label: m.access_col_state() },
    ...(writes ? [{ key: "actions", label: m.access_col_actions(), align: "right" as const }] : []),
  ];
  return (
    <Card>
      <CardHeader title={m.access_members_title()} />
      <Table columns={columns} caption={m.access_members_title()}>
        {members.map((member) => {
          const name = member.name ?? m.access_unnamed();
          const own = member.accountId === selfId;
          return (
            <tr key={member.accountId}>
              <Cell strong>
                <span className="flex flex-wrap items-center gap-2">
                  {name}
                  {own && <Badge tone="info">{m.access_you()}</Badge>}
                </span>
              </Cell>
              <Cell>
                <span className="flex flex-wrap gap-1.5">
                  {sortRoles(member.roles).map((role) => (
                    <Badge key={role}>{roleInfo(role)?.name() ?? role}</Badge>
                  ))}
                  {member.readOnly && <Badge>{m.access_read_only()}</Badge>}
                </span>
              </Cell>
              <Cell muted>
                {member.active ? m.access_state_active() : m.access_state_deactivated()}
              </Cell>
              {writes && (
                <td className="text-right">
                  <span className="flex flex-wrap justify-end gap-1.5">
                    {canChangeRoles(member, selfId, grantable) && (
                      <Button
                        variant="secondary"
                        aria-label={m.access_change_roles_for({ name })}
                        onClick={() => onChange(member)}
                      >
                        {m.access_change_roles()}
                      </Button>
                    )}
                    {canRevoke(member, selfId) && (
                      <Button
                        variant="ghost"
                        aria-label={m.access_revoke_for({ name })}
                        onClick={() => onRevoke(member)}
                      >
                        {m.access_revoke()}
                      </Button>
                    )}
                  </span>
                </td>
              )}
            </tr>
          );
        })}
      </Table>
    </Card>
  );
}
