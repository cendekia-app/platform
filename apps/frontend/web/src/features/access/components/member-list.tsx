import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { UserMinusIcon, UserSwitchIcon } from "@phosphor-icons/react";

import type { Member } from "../model/access-repository";
import { canChangeRoles, canRevoke, roleInfo, sortRoles, type MemberRole } from "../model/roles";
import { PersonRow, type PersonAction } from "./person-row";

type Props = {
  members: readonly Member[];
  selfId: string | null;
  /** The roles the caller may give; empty hides every action (spec 0005 FR-027). */
  grantable: readonly MemberRole[];
  onChange: (member: Member) => void;
  onRevoke: (member: Member) => void;
};

const change = <UserSwitchIcon aria-hidden />;
const take = <UserMinusIcon aria-hidden />;

/** The unit's members: name, roles and, for people the caller may touch, changing or taking away their access. */
export function MemberList({ members, selfId, grantable, onChange, onRevoke }: Props) {
  return (
    <Card>
      <CardHeader title={m.access_members_title()} />
      <ul className="p-1.5 pt-0" aria-label={m.access_members_title()}>
        {members.map((member) => {
          const name = member.name ?? m.access_unnamed();
          const actions: PersonAction[] = [];
          if (canChangeRoles(member, selfId, grantable))
            actions.push({
              key: "roles",
              label: m.access_change_roles(),
              icon: change,
              onSelect: () => onChange(member),
            });
          if (grantable.length > 0 && canRevoke(member, selfId))
            actions.push({
              key: "revoke",
              label: m.access_revoke(),
              icon: take,
              grave: true,
              onSelect: () => onRevoke(member),
            });
          return (
            <PersonRow
              key={member.accountId}
              name={name}
              detail={
                <span className="mt-1 flex flex-wrap gap-1.5">
                  {member.accountId === selfId && <Badge tone="info">{m.access_you()}</Badge>}
                  {sortRoles(member.roles).map((role) => (
                    <Badge key={role}>{roleInfo(role)?.name() ?? role}</Badge>
                  ))}
                  {member.readOnly && <Badge>{m.access_read_only()}</Badge>}
                </span>
              }
              badge={!member.active && <Badge>{m.access_state_deactivated()}</Badge>}
              menuLabel={m.access_manage({ name })}
              actions={actions}
            />
          );
        })}
      </ul>
    </Card>
  );
}
