import type { Achievement } from "@cendekia/api-client/affairs";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DataList } from "@cendekia/ui/components/data-list";

import { achievers, fields, levels } from "../model/achievement";

/** Achievements by day, newest first; the pupils are left out inside one pupil's own record. */
export function AchievementList({
  items,
  onOpen,
}: {
  items: readonly Achievement[];
  onOpen?: (one: Achievement) => void;
}) {
  return (
    <DataList
      columns={[
        { label: m.aff_ach(), main: true },
        ...(onOpen ? [{ label: m.aff_pupil(), width: "w-56", hide: "@xl" as const }] : []),
        // Strong keeps the level on a phone, where only one more column fits.
        { label: m.aff_ach_level(), width: "w-36", strong: true },
        { label: m.aff_ach_field(), width: "w-28", hide: "@2xl" },
        { label: m.aff_date(), width: "w-28", hide: "@lg" },
      ]}
      rows={items.map((one) => ({
        key: one.id,
        onClick: onOpen && (() => onOpen(one)),
        cells: [
          onOpen ? (
            <span key="title" className="flex min-w-0 flex-col gap-0.5">
              {one.title}
              <span className="font-normal text-muted-foreground @xl:hidden">{achievers(one)}</span>
            </span>
          ) : (
            one.title
          ),
          ...(onOpen ? [achievers(one)] : []),
          levels[one.level](),
          fields[one.field](),
          formatDate(new Date(one.achievedOn)),
        ],
      }))}
    />
  );
}
