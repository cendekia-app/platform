import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { ArrowDownTrayIcon } from "@heroicons/react/20/solid";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import type { Found } from "~/components/directory/person-picker";
import { Failure } from "~/components/forms/form-sheet";
import { downloadTable, readTable } from "~/lib/spreadsheet";

import { studentsByNis } from "../hooks/fees-api";
import {
  arrearHeader,
  mostArrears,
  readArrears,
  sameName,
  type Problem,
  type SheetDebt,
} from "../model/arrear-sheet";
import { kinds } from "../model/words";

const shown = 20;

/** Fills the list from a spreadsheet. A file with one wrong row adds nothing, so nobody has to work out what got in. */
export function ArrearsUpload({
  unit,
  cutoff,
  room,
  onAdd,
}: {
  unit: string;
  cutoff: string;
  /** How many more debts this proposal can hold. */
  room: number;
  onAdd: (debts: (SheetDebt & { person: Found })[]) => void;
}) {
  const [problems, setProblems] = useState<Problem[]>([]);
  const [failure, setFailure] = useState<string>();
  const [busy, setBusy] = useState(false);

  async function read(file: File) {
    setProblems([]);
    setFailure(undefined);
    setBusy(true);
    try {
      const table = await readTable(file).catch(() => undefined);
      if (!table) {
        setFailure(m.fee_sheet_unreadable());
        return;
      }
      const sheet = readArrears(table, cutoff);
      if (sheet.problems.length) {
        setProblems(sheet.problems);
        return;
      }
      if (!sheet.debts.length) {
        setFailure(m.fee_sheet_empty());
        return;
      }
      if (sheet.debts.length > room) {
        setFailure(m.fee_sheet_full({ count: sheet.debts.length, room, most: mostArrears }));
        return;
      }
      const people = await studentsByNis(
        unit,
        sheet.debts.map(({ nis }) => nis),
      );
      const wrong: Problem[] = [];
      const found = sheet.debts.flatMap((debt) => {
        const person = people.get(debt.nis);
        if (!person) wrong.push({ line: debt.line, text: m.fee_sheet_unknown({ nis: debt.nis }) });
        else if (debt.name && !sameName(debt.name, person.name))
          wrong.push({
            line: debt.line,
            text: m.fee_sheet_other_name({ nis: debt.nis, name: person.name }),
          });
        else return [{ ...debt, person }];
        return [];
      });
      if (wrong.length) {
        setProblems(wrong);
        return;
      }
      onAdd(found);
      toast.success(m.fee_sheet_added({ count: found.length }));
    } catch (error) {
      setFailure(errorMessage(error));
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="flex flex-col gap-3 rounded-lg border p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="text-sm font-semibold">{m.fee_sheet_title()}</h3>
        <Button
          variant="secondary"
          className="pointer-coarse:min-h-11"
          onClick={() =>
            void downloadTable(
              {
                header: arrearHeader(),
                rows: [["", "", kinds.spp(), "SPP November 2026", "30/11/2026", 300_000]],
                text: [0],
              },
              m.fee_sheet_file(),
              "xlsx",
            )
          }
        >
          <ArrowDownTrayIcon aria-hidden />
          {m.fee_sheet_example()}
        </Button>
      </div>
      <p className="text-sm text-muted-foreground">{m.fee_sheet_note()}</p>
      <FileDrop
        files={[]}
        onFiles={([file]) => file && void read(file)}
        accept=".xlsx,.csv"
        hint={m.fee_sheet_hint()}
        maxBytes={2 * 1024 * 1024}
        multiple={false}
        disabled={busy}
      />
      {busy && <output className="text-sm">{m.fee_sheet_reading()}</output>}
      <Failure text={failure} />
      {problems.length > 0 && (
        <div role="alert" className="flex flex-col gap-1 text-sm">
          <p className="font-medium text-destructive-ink">{m.fee_sheet_problems()}</p>
          <ul className="flex flex-col gap-1">
            {problems.slice(0, shown).map(({ line, text }) => (
              <li key={`${line}-${text}`}>{m.fee_sheet_line({ line, text })}</li>
            ))}
          </ul>
          {problems.length > shown && (
            <p className="text-muted-foreground">
              {m.fee_sheet_more({ count: problems.length - shown })}
            </p>
          )}
        </div>
      )}
    </section>
  );
}
