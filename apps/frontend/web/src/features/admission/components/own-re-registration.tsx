import type { OwnApplication, OwnLaterPart, OwnStatement } from "@cendekia/api-client/admission";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { AnswerParts } from "~/components/forms/answer-parts";
import { FormDialog } from "~/components/forms/form-sheet";

import { ownApplicationApi } from "../hooks/own-application-api";
import { missingNames } from "../model/form-plan";
import { PhotoList } from "./photo-list";
import { StatementList, StatementText, StatementWindow } from "./statement-list";

/** What the family still does once the child has the seat (0059 FR-012). Each part is saved on its own. */
export function OwnReRegistration({
  code,
  own,
  later: { sections, missing, statements },
  onChanged,
}: {
  code: string;
  own: OwnApplication;
  later: OwnLaterPart;
  onChanged: (next: OwnApplication) => void;
}) {
  const [reading, read] = useState<OwnStatement>();
  const { laterDocuments } = own.wave;
  return (
    <>
      {(sections.length > 0 || statements.length > 0) && (
        <section className="flex min-w-0 flex-col gap-1">
          <h2 className="text-md font-semibold">{m.adm_reregister()}</h2>
          {missing.length > 0 && (
            <p className="text-sm text-warning-ink">
              {m.adm_form_missing({ questions: missingNames(sections, missing).join(", ") })}
            </p>
          )}
          {sections.length > 0 && (
            <AnswerParts
              parts={sections}
              writes={() => true}
              save={({ key }, answers, agreed) =>
                ownApplicationApi.saveAnswers(code, key, { answers, agreed })
              }
              onSaved={onChanged}
              explain={errorMessage}
            />
          )}
          {statements.length > 0 && (
            <StatementList
              rows={statements.map((statement) => ({
                number: statement.number,
                title: statement.title,
                agreed:
                  statement.agreedAt &&
                  m.apply_statement_agreed_on({ date: formatDate(statement.agreedAt) }),
                read: () => read(statement),
              }))}
            />
          )}
        </section>
      )}
      {laterDocuments.length > 0 && (
        <PhotoList code={code} own={own} documents={laterDocuments} onChanged={onChanged} />
      )}
      {reading?.agreedAt && <StatementWindow {...reading} onClose={() => read(undefined)} />}
      {reading && !reading.agreedAt && (
        <FormDialog
          wide
          title={reading.title}
          submit={m.apply_statement_agree()}
          send={() => ownApplicationApi.agree(code, [reading.number])}
          onSaved={(next) => {
            read(undefined);
            toast.success(m.apply_statement_agreed());
            onChanged(next);
          }}
          onClose={() => read(undefined)}
        >
          {() => <StatementText>{reading.text}</StatementText>}
        </FormDialog>
      )}
    </>
  );
}
