import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useMemo, useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

const largest = 1024 * 1024;

/** What a pasted table holds. */
export type TableFound<T> = {
  /** What to bring in; undefined when nothing is new. */
  value?: T;
  /** In words, what was read. */
  summary: string;
  /** NIS that are not in this class. */
  unknown: readonly string[];
  /** In words, the cells that were left out. */
  skipped?: string;
};

/** Takes a table from a file or the clipboard and shows what it read. Nothing is saved here. */
export function PasteTableSheet<T>({
  title,
  example,
  hint,
  fileHint = m.exm_import_file_plain(),
  submit = m.exm_import_do(),
  noHeader,
  read,
  onBring,
  onClose,
}: {
  title: string;
  example: string;
  hint: string;
  /** Which files it takes, when they come from more than a spreadsheet. */
  fileHint?: string;
  submit?: string;
  noHeader: string;
  /** Undefined when the header is missing. */
  read: (text: string) => TableFound<T> | undefined;
  onBring: (value: T) => void;
  onClose: () => void;
}) {
  const [text, setText] = useState("");
  const [files, setFiles] = useState<File[]>([]);
  const found = useMemo(() => read(text), [read, text]);
  return (
    <FormDialog
      title={title}
      submit={submit}
      send={async () => {
        if (!found) throw new FormError(noHeader);
        if (found.value === undefined) throw new FormError(m.exm_import_nothing());
        return found.value;
      }}
      onSaved={onBring}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          <Field label={m.exm_import_file()}>
            <FileDrop
              files={files}
              multiple={false}
              accept=".csv,.txt,text/csv,text/plain"
              hint={fileHint}
              maxBytes={largest}
              onFiles={(next) => {
                changed();
                setFiles(next);
                void (next[0]?.text() ?? Promise.resolve("")).then(setText);
              }}
            />
          </Field>
          <Field label={m.exm_import_text()} hint={hint}>
            <Textarea
              name="table"
              className="max-h-64 font-mono"
              placeholder={example}
              value={text}
              onChange={(event) => setText(event.target.value)}
            />
          </Field>
          {text.trim() &&
            (found ? (
              <Found found={found} />
            ) : (
              <p className="text-sm text-warning-ink">{noHeader}</p>
            ))}
        </>
      )}
    </FormDialog>
  );
}

function Found({ found: { summary, unknown, skipped } }: { found: TableFound<unknown> }) {
  return (
    <output className="flex flex-col gap-1 text-sm">
      <span className="font-medium">{summary}</span>
      {unknown.length > 0 && (
        <span className="text-warning-ink">
          {m.exm_import_unknown({ list: unknown.slice(0, 5).join(", ") })}
          {unknown.length > 5 && ` (+${formatNumber(unknown.length - 5)})`}
        </span>
      )}
      {skipped && <span className="text-warning-ink">{skipped}</span>}
    </output>
  );
}
