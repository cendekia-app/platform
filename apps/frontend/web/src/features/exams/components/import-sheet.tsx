import type { ExamSitting } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useMemo, useState } from "react";

import { FormError } from "~/api/errors";
import { FormSheet } from "~/components/forms/form-sheet";

import { readTable, type Drafts, type Imported } from "../model/answers";

const largest = 1024 * 1024;

/** Answers from a spreadsheet or a scanner's file. They land in the table to look over before saving. */
export function ImportSheet({
  sitting,
  onBring,
  onClose,
}: {
  sitting: ExamSitting;
  onBring: (drafts: Drafts) => void;
  onClose: () => void;
}) {
  const [text, setText] = useState("");
  const [files, setFiles] = useState<File[]>([]);
  const found = useMemo(() => readTable(text, sitting.paper.items, sitting.items), [text, sitting]);
  const drafts = Object.keys(found.drafts).length;
  return (
    <FormSheet
      title={m.exm_import()}
      submit={m.exm_import_do()}
      send={async () => {
        if (!found.columns) throw new FormError(m.exm_import_no_header());
        if (!drafts) throw new FormError(m.exm_import_nothing());
        return found.drafts;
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
              hint={m.exm_import_file_hint()}
              maxBytes={largest}
              onFiles={(next) => {
                changed();
                setFiles(next);
                void (next[0]?.text() ?? Promise.resolve("")).then(setText);
              }}
            />
          </Field>
          <Field label={m.exm_import_text()} hint={m.exm_import_hint()}>
            <Textarea
              name="table"
              className="max-h-64 font-mono"
              placeholder={m.exm_import_example()}
              value={text}
              onChange={(event) => setText(event.target.value)}
            />
          </Field>
          {text.trim() && <Found found={found} />}
        </>
      )}
    </FormSheet>
  );
}

function Found({ found }: { found: Imported }) {
  if (!found.columns) return <p className="text-sm text-warning-ink">{m.exm_import_no_header()}</p>;
  return (
    <output className="flex flex-col gap-1 text-sm">
      <span className="font-medium">
        {m.exm_import_found({
          pupils: formatNumber(found.pupils),
          columns: formatNumber(found.columns),
        })}
      </span>
      {found.unknown.length > 0 && (
        <span className="text-warning-ink">
          {m.exm_import_unknown({ list: found.unknown.slice(0, 5).join(", ") })}
        </span>
      )}
      {found.invalid > 0 && (
        <span className="text-warning-ink">
          {m.exm_import_invalid({ count: formatNumber(found.invalid) })}
        </span>
      )}
    </output>
  );
}
