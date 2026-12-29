import type { LibraryCopy } from "@cendekia/api-client/library";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";

import { whereabouts } from "../model/book";

/** The copies of a title. Who has one is told at the desk, not here. */
export function CopiesList({
  copies,
  chosen,
  onChoose,
  onOpen,
}: {
  copies: readonly LibraryCopy[];
  /** The copies whose labels are printed. */
  chosen: Set<string>;
  /** Absent for who may not print labels. */
  onChoose?: (ids: Set<string>) => void;
  onOpen?: (copy: LibraryCopy) => void;
}) {
  if (!copies.length) return <EmptyState title={m.lib_no_copies()} />;
  return (
    <DataList
      {...(onChoose && { selected: chosen, onSelect: onChoose })}
      columns={[
        { label: m.lib_code(), main: true },
        { label: m.lib_due_on(), width: "w-40", hide: "@md" },
        { label: m.lib_state(), width: "w-32" },
      ]}
      rows={copies.map((copy) => {
        const { tone, label } = whereabouts(copy);
        return {
          key: copy.id,
          ...(onOpen && { onClick: () => onOpen(copy) }),
          cells: [
            copy.code,
            copy.dueOn ? formatDate(copy.dueOn) : "–",
            <Badge key="state" tone={tone}>
              {label}
            </Badge>,
          ],
        };
      })}
    />
  );
}
