import type { FormAnswers, FormSection } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { AnswerParts } from "~/components/forms/answer-parts";

import { admissionApi } from "../hooks/admission-api";
import { missingNames } from "../model/form-plan";
import type { Access } from "../model/intake";

type Props = {
  unit: string;
  /** The application, or the online form before the office takes it in. */
  id: string;
  can: Access;
  /** Reads it all, or with health, income and document numbers, which the server records. */
  read: (sensitive: boolean) => Promise<FormAnswers>;
  /** The office may still write what the family tells at the counter. */
  writable?: boolean;
  onSaved?: () => void;
};

/** The answers of an application, without health, income and document numbers. */
export const answersQuery = (
  unit: string,
  id: string,
  read = () => admissionApi.answers(unit, id),
) => ({ queryKey: ["admission", unit, "answers", id], queryFn: read, gcTime: 0 });

/** What the family wrote beside the child and the guardian. Nothing shows when the wave asks no more. */
export function FormAnswersList({ unit, id, can, read, writable = false, onSaved }: Props) {
  const query = useQuery(answersQuery(unit, id, () => read(false)));
  if (query.data?.sections.length === 0) return null;
  const writes = (part: FormSection) => writable && (!part.sensitive || can.sensitive.write);
  return (
    <section>
      <h3 className="mb-1 text-sm font-medium">{m.adm_form_answers()}</h3>
      <ListState query={query} explain={errorMessage}>
        {({ sections, missing, version }) => (
          <>
            {missing.length > 0 && (
              <p className="text-sm text-warning-ink">
                {m.adm_form_missing({ questions: missingNames(sections, missing).join(", ") })}
              </p>
            )}
            <AnswerParts
              parts={sections.filter(({ sensitive }) => !sensitive || can.sensitive.read)}
              writes={writes}
              open={async ({ key }) => {
                const part = (await read(true)).sections.find((one) => one.key === key);
                if (!part) throw new Error("answers");
                return part;
              }}
              save={({ key }, answers, agreed) =>
                admissionApi.saveAnswers(unit, { id, version }, key, { answers, agreed })
              }
              onSaved={() => {
                void query.refetch();
                onSaved?.();
              }}
              explain={errorMessage}
            />
          </>
        )}
      </ListState>
    </section>
  );
}
