import type {
  Application,
  FormAnswers,
  FormSection,
  Intake,
  IntakeDocumentsItem,
} from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";
import { useQuery } from "@tanstack/react-query";

import { useLetterhead } from "~/hooks/use-letterhead";
import { agreementOf, answered, labelOf } from "~/lib/biodata";
import { plainDay } from "~/lib/day-text";

import { admissionApi } from "../hooks/admission-api";
import { applicantFacts, deskApplicant } from "../model/applicant-facts";
import { relationships } from "../model/form";
import { wantedSections } from "../model/form-plan";
import { day, paperName, waveName } from "../model/intake";
import { PrintSheet } from "./print-sheet";

type Line = {
  key: string;
  label: string;
  value?: string | undefined;
  choices?: string[];
  tall?: boolean;
};

const Box = ({ ticked = false }: { ticked?: boolean }) => (
  <span className="relative mr-1.5 inline-block size-[3.4mm] shrink-0 border border-current align-[-0.4mm]">
    {ticked && (
      <span className="absolute inset-0 grid place-items-center text-[8pt] leading-none">✓</span>
    )}
  </span>
);

/** Choices to tick while they fit beside the question; a longer list gets a line to write on. */
const mostBoxes = 8;

const linesOf = (lines: readonly Line[], filled: boolean) => (
  <dl>
    {lines.map(({ key, label, value, choices = [], tall }) => (
      // A grid of its own, so a page never ends inside a question.
      <div key={key} className="grid break-inside-avoid grid-cols-[60mm_1fr] gap-x-4">
        <dt className="pt-2">{label}</dt>
        <dd
          className={cn(
            "min-h-[8mm] pt-2",
            (filled || !choices.length || choices.length > mostBoxes) &&
              "border-b border-dotted border-current",
            !filled && tall && "min-h-[18mm]",
          )}
        >
          {filled ? (
            <b>{value ?? "-"}</b>
          ) : (
            choices.length <= mostBoxes && (
              <span className="flex flex-wrap gap-x-5 gap-y-1">
                {choices.map((choice) => (
                  <span key={choice}>
                    <Box />
                    {choice}
                  </span>
                ))}
              </span>
            )
          )}
        </dd>
      </div>
    ))}
  </dl>
);

const heading = (title: string) => (
  <h2 className="doc-rule mt-6 break-after-avoid border-b pb-1 font-bold">{title}</h2>
);

const sectionLines = (section: FormSection, later: boolean): Line[] => {
  const given = answered(section);
  return section.fields
    .filter((field) => !!field.later === later)
    .map((field) => ({
      key: field.key,
      label: labelOf(field),
      value: given.find(({ key }) => key === field.key)?.value,
      choices: field.kind === "choice" ? field.choices.map(labelOf) : [],
      tall: field.kind === "text",
    }));
};

const sectionsOf = (sections: readonly FormSection[], later: boolean, filled: boolean) =>
  sections.map((section) => {
    const lines = sectionLines(section, later);
    if (!lines.length) return null;
    return (
      <section key={section.key}>
        {heading(labelOf(section))}
        {linesOf(lines, filled)}
        {section.needsAgreement && !filled && (
          <p className="mt-2 break-inside-avoid">
            <Box />
            {agreementOf(section.key)}
          </p>
        )}
      </section>
    );
  });

const papersOf = (
  title: string,
  papers: readonly IntakeDocumentsItem[] | undefined,
  own: readonly string[] | undefined,
  seen: readonly IntakeDocumentsItem[],
) =>
  !!papers?.length && (
    <section className="break-inside-avoid">
      {heading(title)}
      <ul className="mt-2 grid grid-cols-2 gap-x-4 gap-y-1.5">
        {papers.map((paper) => (
          <li key={paper}>
            <Box ticked={seen.includes(paper)} />
            {paperName(paper, own)}
          </li>
        ))}
      </ul>
    </section>
  );

/** Never alone on a page: a signature belongs under what is signed. */
const signature = () => (
  <div className="mt-8 ml-auto w-1/2 break-before-avoid break-inside-avoid">
    <p>{m.adm_sheet_place_date()}</p>
    <div className="doc-sign-space" />
    <p className="doc-rule border-t pt-1">{m.adm_sheet_signature()}</p>
  </div>
);

type Asked = Pick<Intake, "form" | "documents" | "laterDocuments">;

/** The whole form of a wave on paper: what a family writes now, then what it writes once the child has the seat. */
function formBody(
  school: string,
  wave: Asked,
  sections: readonly FormSection[],
  row?: Pick<Application, "child" | "guardian" | "seen" | "agreements">,
) {
  const filled = !!row;
  const child = row?.child;
  const guardian = row?.guardian;
  const own = wave.form?.ownPapers;
  const statements = wave.form?.statements ?? [];
  const later =
    sections.some(({ fields }) => fields.some((field) => field.later)) ||
    !!wave.laterDocuments?.length ||
    statements.length > 0;
  return (
    <>
      {heading(m.adm_child())}
      {linesOf(
        [
          { key: "name", label: m.staff_name(), value: child?.name },
          {
            key: "gender",
            label: m.staff_gender(),
            value: child && (child.gender === "male" ? m.staff_male() : m.staff_female()),
            choices: [m.staff_female(), m.staff_male()],
          },
          { key: "place", label: m.pupil_birthplace(), value: child?.birthPlace },
          { key: "birth", label: m.pupil_birthday(), value: child && plainDay(child.birthDate) },
          { key: "from", label: m.adm_previous_school(), value: child?.previousSchool },
          { key: "nisn", label: m.pupil_nisn(), value: child?.nisn },
        ],
        filled,
      )}
      {heading(m.adm_guardian())}
      {linesOf(
        [
          { key: "name", label: m.staff_name(), value: guardian?.name },
          {
            key: "relationship",
            label: m.adm_relationship(),
            value: guardian && relationships[guardian.relationship](),
            choices: Object.values(relationships).map((name) => name()),
          },
          { key: "phone", label: m.family_phone(), value: guardian?.phone },
        ],
        filled,
      )}
      {sectionsOf(sections, false, filled)}
      {papersOf(m.adm_sheet_papers(), wave.documents, own, row?.seen ?? [])}
      <p className="mt-6 break-inside-avoid">
        {!filled && <Box />}
        {m.apply_consent({ school })}
      </p>
      {signature()}
      {later && (
        <>
          <h2 className="mt-8 break-after-avoid text-center font-bold uppercase">
            {m.adm_sheet_later()}
          </h2>
          {sectionsOf(sections, true, filled)}
          {papersOf(m.adm_sheet_papers_later(), wave.laterDocuments, own, row?.seen ?? [])}
          {statements.map(({ title, text }, at) => {
            const agreed = row?.agreements.find(({ statement }) => statement === at + 1);
            return (
              <section key={title} className="break-inside-avoid">
                {heading(title)}
                <p className="mt-2 whitespace-pre-line">{text}</p>
                <p className="mt-2">
                  <Box ticked={!!agreed} />
                  {agreed
                    ? m.apply_statement_agreed_on({ date: day(agreed.by.at) })
                    : m.apply_statement_agree()}
                </p>
              </section>
            );
          })}
          {signature()}
        </>
      )}
    </>
  );
}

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
          body: formBody(school?.name ?? "", wave, wantedSections(wave, catalogue)),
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
              {formBody(
                school?.name ?? "",
                wave,
                answers.sections.filter(({ sensitive }) => !sensitive),
                row,
              )}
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
