import type { BookEntry } from "@cendekia/api-client/accounting";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";

import { Facts } from "~/components/display/fact-list";

import { EntryLines } from "./entry-lines";
import type { OpenBooks } from "./with-books";

/** One entry as it was recorded. It never changes; a mistake is cancelled and recorded again. */
export function EntryReader({
  entry,
  books,
  onCancel,
  onClose,
}: {
  entry: BookEntry;
  books: OpenBooks;
  onCancel?: () => void;
  onClose: () => void;
}) {
  const settled = !!entry.reversedBy || !!entry.reverses;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{entry.number}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <EntryState entry={entry} />
          <Facts
            items={[
              { label: m.acc_memo(), value: entry.memo },
              { label: m.acc_day(), value: formatDate(new Date(entry.day)) },
              { label: m.acc_proof(), value: entry.proof || "–" },
              ...(entry.reason ? [{ label: m.grd_reason(), value: entry.reason }] : []),
            ]}
          />
          <div className="mt-5">
            <EntryLines lines={entry.lines} books={books} />
          </div>
        </SheetBody>
        {onCancel && !settled && (
          <SheetFooter>
            <Button className="sm:ml-auto" variant="danger" onClick={onCancel}>
              {m.acc_cancel_action()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

/** Says that an entry was cancelled, or that it cancels another. */
export function EntryState({ entry }: { entry: BookEntry }) {
  if (entry.reversedBy) return <Badge tone="danger">{m.acc_is_cancelled()}</Badge>;
  if (entry.reverses) return <Badge tone="neutral">{m.acc_is_mirror()}</Badge>;
  if (entry.opening) return <Badge tone="info">{m.acc_opening()}</Badge>;
  return null;
}
