import type {
  Application,
  FormStatement,
  Intake,
  IntakeDocumentsItem,
} from "@cendekia/api-client/admission";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { CheckList } from "~/components/forms/check-list";
import { FormDialog } from "~/components/forms/form-sheet";

import { admissionApi } from "../hooks/admission-api";
import { text } from "../model/form";
import { paperName } from "../model/intake";
import { SeenPapers } from "./seen-papers";
import { StatementList, StatementText, StatementWindow } from "./statement-list";

/** What a child with a seat still owes, and who agreed to what (0059 FR-012). */
export function ReRegistration({
  wave,
  row,
  onNote,
}: {
  wave: Intake;
  row: Application;
  /** There when this person may note it now. */
  onNote: (() => void) | undefined;
}) {
  const [reading, read] = useState<FormStatement>();
  const papers = wave.laterDocuments ?? [];
  const statements = wave.form?.statements ?? [];
  return (
    <section>
      <div className="mb-2 flex min-h-9 flex-wrap items-center justify-between gap-2">
        <div>
          <h3 className="text-sm font-medium">{m.adm_reregister()}</h3>
          {row.unfinished !== undefined && (
            <p
              className={
                row.unfinished ? "text-sm text-warning-ink" : "text-sm text-muted-foreground"
              }
            >
              {row.unfinished
                ? m.adm_reregister_open({ count: row.unfinished })
                : m.adm_reregister_complete()}
            </p>
          )}
        </div>
        {onNote && papers.length + statements.length > 0 && (
          <Button onClick={onNote}>{m.adm_reregister_note()}</Button>
        )}
      </div>
      {papers.length > 0 && <SeenPapers papers={papers} wave={wave} row={row} />}
      {statements.length > 0 && (
        <StatementList
          className="mt-2"
          rows={statements.map((statement, at) => {
            const agreed = row.agreements.find((one) => one.statement === at + 1);
            return {
              number: at + 1,
              title: statement.title,
              agreed:
                agreed &&
                m.adm_statement_agreed({ name: agreed.name, date: formatDate(agreed.by.at) }),
              read: () => read(statement),
            };
          })}
        />
      )}
      {reading && <StatementWindow {...reading} onClose={() => read(undefined)} />}
    </section>
  );
}

/** A family with a seat at the counter: the papers it brings and the statements it agrees to. */
export function ReRegisterDialog({
  unit,
  wave,
  row,
  onSaved,
  onClose,
}: {
  unit: string;
  wave: Intake;
  row: Application;
  onSaved: (row: Application) => void;
  onClose: () => void;
}) {
  const papers = wave.laterDocuments ?? [];
  const [seen, setSeen] = useState<IntakeDocumentsItem[]>(() =>
    papers.filter((key) => row.seen.includes(key)),
  );
  const [agreed, setAgreed] = useState<readonly number[]>([]);
  const waiting = (wave.form?.statements ?? [])
    .map((statement, at) => Object.assign({ number: at + 1 }, statement))
    .filter(({ number }) => !row.agreements.some(({ statement }) => statement === number));
  return (
    <FormDialog
      wide
      title={m.adm_reregister_title({ name: row.name })}
      submit={m.adm_save()}
      send={(_, form) =>
        admissionApi.reRegister(unit, row, {
          documentsSeen: seen,
          statements: [...agreed],
          ...(agreed.length ? { agreedBy: text(form, "agreedBy") } : {}),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {papers.length > 0 && (
            <CheckList
              label={m.adm_documents_seen()}
              options={papers.map((key) => ({
                value: key,
                label: paperName(key, wave.form?.ownPapers),
              }))}
              value={seen}
              onChange={(next) => {
                changed();
                setSeen(papers.filter((key) => next.includes(key)));
              }}
            />
          )}
          {waiting.length > 0 && (
            <fieldset className="flex min-w-0 flex-col gap-2">
              <legend className="text-sm font-medium">{m.adm_statements()}</legend>
              <p className="text-sm text-muted-foreground">{m.adm_statements_ask()}</p>
              <ul className="divide-y rounded-lg border">
                {waiting.map(({ number, title, text: words }) => (
                  <li key={number} className="flex flex-col gap-1 px-4 py-2.5">
                    <label className="flex min-h-11 cursor-pointer items-center gap-3 text-sm font-medium">
                      <Checkbox
                        checked={agreed.includes(number)}
                        onCheckedChange={(on) => {
                          changed();
                          setAgreed(
                            on === true
                              ? [...agreed, number]
                              : agreed.filter((one) => one !== number),
                          );
                        }}
                      />
                      <span className="min-w-0 wrap-anywhere">{title}</span>
                    </label>
                    <StatementText>{words}</StatementText>
                  </li>
                ))}
              </ul>
            </fieldset>
          )}
          {agreed.length > 0 && (
            <Field label={m.adm_agreed_by()} error={errors.agreedBy}>
              <Input
                name="agreedBy"
                required
                maxLength={150}
                pattern=".*\S.*"
                title={m.form_required()}
                defaultValue={row.guardian?.name}
              />
            </Field>
          )}
        </>
      )}
    </FormDialog>
  );
}
