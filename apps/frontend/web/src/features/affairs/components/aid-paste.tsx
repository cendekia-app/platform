import type { AidRecord } from "@cendekia/api-client/affairs";
import { formatIsoDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useRef, useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { useRepositories } from "~/providers/repositories";

import { type Match, matchResult, progressOf, readResult, refusals, sources } from "../model/aid";

export type PasteResult = { saved: number; failed: { id: string; name: string; reason: string }[] };

const largest = 1024 * 1024;

function useResultFile() {
  const reading = useRef<File | null>(null);
  const [files, setFiles] = useState<File[]>([]);
  const [text, setText] = useState("");
  const [failed, setFailed] = useState(false);
  const paste = (value: string) => {
    reading.current = null;
    setFiles([]);
    setText(value);
    setFailed(false);
  };
  const select = async (next: File[]) => {
    const file = next[0];
    paste("");
    if (!file) return;
    setFiles(next);
    reading.current = file;
    try {
      const contents = await file.text();
      if (reading.current === file) setText(contents);
    } catch {
      if (reading.current === file) setFailed(true);
    }
  };
  return { files, text, failed, paste, select };
}

function pendingBatches(records: readonly AidRecord[]) {
  // One batch is one source and period that still waits for its decision.
  return [
    ...new Map(
      records
        .filter((one) => one.decision === "pending")
        .map(({ source, period }) => [`${source}/${period}`, { source, period }]),
    ),
  ];
}

/** An official result by NISN. It shows what each row matches, and saves only after the person asks. */
export function AidPaste({
  unit,
  records,
  onSaved,
  onClose,
}: {
  unit: string;
  records: readonly AidRecord[];
  onSaved: (result: PasteResult) => void;
  onClose: () => void;
}) {
  const { affairs } = useRepositories();
  const [today] = useState(() => formatIsoDate(new Date()));
  const batches = pendingBatches(records);
  const [picked, pick] = useState(batches[0]?.[0] ?? "");
  const [decidedOn, decide] = useState(today);
  const { text, files, failed, paste, select } = useResultFile();
  const batch = batches.find(([id]) => id === picked)?.[1];
  const rows = readResult(text);
  const found = batch && rows ? matchResult(rows, records, { ...batch, decidedOn }) : [];
  const ready = found.filter((row) => !row.refusal);
  return (
    <FormDialog
      title={m.aff_aid_paste()}
      submit={m.aff_aid_paste_save({ count: formatNumber(ready.length) })}
      send={async () => {
        if (!rows)
          throw new FormError(failed ? m.aff_aid_file_failed() : m.aff_aid_paste_no_header());
        if (!ready.length) throw new FormError(m.aff_aid_paste_nothing());
        const result: PasteResult = { saved: 0, failed: [] };
        // One at a time: each row has its own version, and one refusal must not stop the rest.
        await ready.reduce(async (previous, { record, amount, nisn }) => {
          await previous;
          if (!record || !amount) return;
          try {
            await affairs.saveAid(unit, record, {
              ...progressOf(record),
              expectedNisn: nisn,
              decision: "awarded",
              decidedOn,
              amount,
            });
            result.saved += 1;
          } catch (error) {
            const name = record.name || record.nisn;
            result.failed.push({ id: record.id, name, reason: errorMessage(error) });
          }
        }, Promise.resolve());
        return result;
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label={m.aff_aid_batch()}>
              <Select
                value={picked}
                options={batches.map(([value, { source, period }]) => ({
                  value,
                  label: `${period}, ${sources[source]()}`,
                }))}
                onValueChange={(value) => {
                  changed();
                  pick(value);
                }}
              />
            </Field>
            <Field label={m.aff_aid_decided_on()}>
              <DatePicker
                name="decidedOn"
                required
                max={today}
                value={decidedOn}
                onChange={(on) => {
                  changed();
                  decide(on);
                }}
              />
            </Field>
          </div>
          <Field label={m.exm_import_file()}>
            <FileDrop
              files={files}
              multiple={false}
              accept=".csv,.txt,text/csv,text/plain"
              hint={m.exm_import_file_plain()}
              maxBytes={largest}
              onFiles={(next) => {
                changed();
                void select(next);
              }}
            />
          </Field>
          {failed && (
            <p role="alert" className="text-sm text-destructive-ink">
              {m.aff_aid_file_failed()}
            </p>
          )}
          <Field label={m.exm_import_text()} hint={m.aff_aid_paste_hint()}>
            <Textarea
              name="table"
              className="max-h-64 font-mono"
              placeholder={m.aff_aid_paste_example()}
              value={text}
              onChange={(event) => paste(event.target.value)}
            />
          </Field>
          {text.trim() &&
            (rows ? (
              <Preview found={found} />
            ) : (
              <p className="text-sm text-warning-ink">{m.aff_aid_paste_no_header()}</p>
            ))}
        </>
      )}
    </FormDialog>
  );
}

function Preview({ found }: { found: readonly Match[] }) {
  const ready = found.filter((row) => !row.refusal).length;
  return (
    <div className="flex flex-col gap-2 text-sm">
      <output className="font-medium">
        {m.aff_aid_paste_found({
          ready: formatNumber(ready),
          refused: formatNumber(found.length - ready),
        })}
      </output>
      <ul className="max-h-64 divide-y overflow-y-auto" aria-label={m.aff_aid_paste_preview()}>
        {found.map(({ nisn, amount, record, refusal }, at) => (
          // A pasted table has no identity of its own, and the rows never move.
          // oxlint-disable-next-line react/no-array-index-key
          <li key={at} className="flex flex-wrap justify-between gap-x-4 py-2">
            <span className="tabular">{[nisn, record?.name].filter(Boolean).join(" · ")}</span>
            <span className={refusal ? "text-warning-ink" : "tabular"}>
              {refusal ? refusals[refusal]() : formatRupiah(amount ?? 0)}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}
