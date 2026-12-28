import type { NewLibraryBook } from "@cendekia/api-client/library";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { PasteTableSheet, type TableFound } from "~/components/data-transfer/paste-table-sheet";
import { Facts } from "~/components/display/fact-list";

import { libraryApi } from "../hooks/library-api";
import { lossText, readBooks, sendBooks, type ImportOutcome, type LeftOut } from "../model/import";

const nobody: readonly string[] = [];

function booksIn(text: string): TableFound<NewLibraryBook[]> | undefined {
  const found = readBooks(text);
  if (!found) return undefined;
  const skipped = lossText(found);
  return {
    ...(found.rows.length ? { value: found.rows } : {}),
    summary: m.lib_import_found({
      books: formatNumber(found.rows.length),
      copies: formatNumber(found.copies),
    }),
    unknown: nobody,
    ...(skipped ? { skipped } : {}),
  };
}

/** Brings in the catalogue of another library system: first the table, then the sending and what came of it. */
export function ImportBooks({
  unit,
  onChanged,
  onClose,
}: {
  unit: string;
  onChanged: () => void;
  onClose: () => void;
}) {
  const [done, setDone] = useState(0);
  const sending = useMutation({
    mutationFn: (rows: NewLibraryBook[]) =>
      sendBooks(rows, (part) => libraryApi.importBooks(unit, part), setDone),
    onSettled: onChanged,
  });
  const rows = sending.variables;
  if (!rows)
    return (
      <PasteTableSheet
        title={m.lib_import_title()}
        example={m.lib_import_example()}
        hint={m.lib_import_hint()}
        fileHint={m.lib_import_file_hint()}
        noHeader={m.lib_import_no_header()}
        submit={m.lib_import()}
        read={booksIn}
        onBring={sending.mutate}
        onClose={onClose}
      />
    );
  const busy = sending.isPending;
  return (
    <Sheet open onOpenChange={(open) => !open && !busy && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.lib_import_title()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          {busy && (
            <output className="text-sm tabular">
              {m.lib_import_busy({ done: formatNumber(done), all: formatNumber(rows.length) })}
            </output>
          )}
          {sending.isError && (
            <p role="alert" className="text-sm text-destructive-ink">
              {errorMessage(sending.error)} {m.lib_import_again()}
            </p>
          )}
          {sending.data && <Outcome outcome={sending.data} />}
        </SheetBody>
        <SheetFooter>
          {sending.isError && <Button onClick={onClose}>{m.lib_close()}</Button>}
          <Button
            className="sm:ml-auto"
            variant="primary"
            loading={busy}
            onClick={sending.isError ? () => sending.mutate(rows) : onClose}
          >
            {sending.isError ? m.lib_try_again() : m.lib_done()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

const reasons: Record<LeftOut["reason"], () => string> = {
  "no-title": m.lib_skip_no_title,
  "bad-code": m.lib_skip_bad_code,
  "code-taken": m.lib_skip_code_taken,
  known: m.lib_skip_known,
};
const shown = 100;

function Outcome({ outcome: { books, copies, leftOut } }: { outcome: ImportOutcome }) {
  return (
    <div className="flex flex-col gap-4">
      <Facts
        items={[
          { label: m.lib_import_books(), value: formatNumber(books) },
          { label: m.lib_import_copies(), value: formatNumber(copies) },
          { label: m.lib_import_left_out(), value: formatNumber(leftOut.length) },
        ]}
      />
      {leftOut.length > 0 && (
        <DataList
          columns={[
            { label: m.lib_title(), main: true },
            { label: m.lib_reason(), width: "w-40" },
          ]}
          rows={leftOut.slice(0, shown).map(({ title, code, reason }, index) => ({
            key: `${index} ${code ?? ""}`,
            cells: [
              <span key="title" className="flex min-w-0 flex-col">
                <span className="line-clamp-2">{title}</span>
                {code && <span className="font-normal text-muted-foreground">{code}</span>}
              </span>,
              reasons[reason](),
            ],
          }))}
        />
      )}
      {leftOut.length > shown && (
        <p className="text-sm text-muted-foreground">
          {m.lib_import_more({ count: formatNumber(leftOut.length - shown) })}
        </p>
      )}
    </div>
  );
}
