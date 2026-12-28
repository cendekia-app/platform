import type { Application, Intake, IntakeDocumentsItem } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import { CheckList } from "~/components/forms/check-list";

import { paperName } from "../model/intake";
import { scoredBySteps } from "../model/steps";
import { FamilyFields } from "./family-fields";

type Errors = Readonly<Record<string, string>>;

/** The counter form: the child, the guardian, and the originals the operator has in hand. */
export function ApplicationFields({
  wave,
  row,
  errors,
  seen,
  onSeen,
  changed,
}: {
  wave: Intake;
  row?: Application;
  errors: Errors;
  seen: IntakeDocumentsItem[];
  onSeen: (seen: IntakeDocumentsItem[]) => void;
  changed: () => void;
}) {
  return (
    <>
      <FamilyFields family={row} errors={errors} changed={changed} />
      {wave.documents.length > 0 && (
        <CheckList
          label={m.adm_documents_seen()}
          options={wave.documents.map((key) => ({
            value: key,
            label: paperName(key, wave.form?.ownPapers),
          }))}
          value={seen}
          onChange={(next) => {
            changed();
            onSeen(wave.documents.filter((key) => next.includes(key)));
          }}
        />
      )}
      {wave.order === "score" && !scoredBySteps(wave) && (
        <Field label={m.adm_score()} optional hint={m.adm_score_hint()} error={errors.score}>
          <Input
            name="score"
            inputMode="decimal"
            maxLength={6}
            className="max-w-40"
            pattern="(100|[0-9]{1,2})([.,][0-9]{1,2})?"
            title={m.adm_bad_score()}
            defaultValue={row?.score?.toString().replace(".", ",")}
          />
        </Field>
      )}
    </>
  );
}
