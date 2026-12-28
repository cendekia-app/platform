import type { Club } from "@cendekia/api-client/affairs";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { UsersIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

/** The members of a club with their attendance this semester. */
export function ClubMembers({
  members,
  hint,
  change,
}: {
  members: Club["members"];
  hint: boolean;
  change: ReactNode;
}) {
  return (
    <Card>
      <CardHeader
        title={m.aff_members()}
        icon={<UsersIcon />}
        actions={members.length > 0 && change}
      />
      {members.length ? (
        <DataList
          columns={[
            { label: m.aff_pupil(), main: true },
            { label: m.aff_class(), width: "w-16", hide: "@lg" },
            { label: m.aff_present(), width: "w-14", align: "right", strong: true },
            { label: m.aff_excused(), width: "w-12", align: "right" },
            { label: m.aff_absent(), width: "w-12", align: "right" },
          ]}
          rows={members.map(({ pupil, className, present, excused, absent }) => ({
            key: pupil.id,
            cells: [
              pupil.name || m.aff_gone(),
              className,
              formatNumber(present),
              formatNumber(excused),
              formatNumber(absent),
            ],
          }))}
        />
      ) : (
        <EmptyState
          icon={<UsersIcon />}
          title={m.aff_members_empty()}
          description={hint ? m.aff_members_empty_hint() : undefined}
          action={change}
        />
      )}
    </Card>
  );
}
