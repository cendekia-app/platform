import type { Application, FormAnswers, Intake } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { useQuery } from "@tanstack/react-query";

import { useLetterhead } from "~/hooks/use-letterhead";

import { admissionApi } from "../hooks/admission-api";
import { applicantFacts, deskApplicant } from "../model/applicant-facts";
import { wantedSections } from "../model/form-plan";
import { day, waveName } from "../model/intake";
import { FormPaper } from "./form-paper";
import { PrintSheet } from "./print-sheet";

/** The form of a wave without answers, for a family that writes on paper (0059 FR-013). */
export function PrintEmptyForm({ unit, wave }: { unit: string; wave: Intake }) {
  const school = useLetterhead(unit).data;
  const catalogue = useQuery({
    queryKey: ["admission", unit, "form-catalogue"],
    queryFn: () => admissionApi.catalogue(unit),
  }).data;
  return (
    <PrintSheet
      label={m.adm_sheet_print_empty()}
      school={school}
      language={wave.language}
      sheet={
        catalogue &&
        (() => ({
          title: m.adm_sheet(),
          facts: [
            { label: m.adm_wave(), value: waveName(wave) },
            { label: m.adm_grade(), value: wave.gradeLevelName },
            { label: m.adm_year(), value: wave.schoolYearName },
            { label: m.adm_sheet_until(), value: day(wave.endsOn) },
          ],
          body: (
            <FormPaper
              school={school?.name ?? ""}
              wave={wave}
              sections={wantedSections(wave, catalogue)}
            />
          ),
        }))
      }
    />
  );
}

/** The form as one family filled it in. Health, income and document numbers stay on the screen. */
export function PrintFilledForm({
  unit,
  wave,
  row,
  answers,
}: {
  unit: string;
  wave: Intake;
  row: Application;
  answers: FormAnswers | undefined;
}) {
  const school = useLetterhead(unit).data;
  return (
    <PrintSheet
      label={m.adm_sheet_print()}
      school={school}
      language={wave.language}
      sheet={
        answers &&
        (() => ({
          title: m.adm_sheet(),
          facts: applicantFacts(deskApplicant(row, wave)),
          body: (
            <>
              <FormPaper
                school={school?.name ?? ""}
                wave={wave}
                sections={answers.sections.filter(({ sensitive }) => !sensitive)}
                row={row}
              />
              {answers.sections.some(({ sensitive }) => sensitive) && (
                <p className="doc-text-small mt-6">{m.adm_sheet_private()}</p>
              )}
            </>
          ),
        }))
      }
    />
  );
}
