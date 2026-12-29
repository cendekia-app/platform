import type {
  Application,
  FormSection,
  Intake,
  IntakeDocumentsItem,
} from "@cendekia/api-client/admission";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";

import { agreementOf, answered, labelOf } from "~/lib/biodata";
import { plainDay } from "~/lib/day-text";

import { relationships } from "../model/form";
import { paperName } from "../model/intake";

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
    .filter((field) => field.later === later)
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
type Written = Pick<Application, "child" | "guardian" | "seen" | "agreements">;

const childLines = (child: Written["child"] | undefined): Line[] => [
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
];

const guardianLines = (guardian: Written["guardian"] | undefined): Line[] => [
  { key: "name", label: m.staff_name(), value: guardian?.name },
  {
    key: "relationship",
    label: m.adm_relationship(),
    value: guardian && relationships[guardian.relationship](),
    choices: Object.values(relationships).map((name) => name()),
  },
  { key: "phone", label: m.family_phone(), value: guardian?.phone },
];

/** What a family writes once the child has the seat. */
function laterPart({ wave, sections, row }: Form) {
  const statements = wave.form?.statements ?? [];
  const asked =
    sections.some(({ fields }) => fields.some((field) => field.later)) ||
    !!wave.laterDocuments?.length ||
    statements.length > 0;
  if (!asked) return null;
  return (
    <>
      <h2 className="mt-8 break-after-avoid text-center font-bold uppercase">
        {m.adm_sheet_later()}
      </h2>
      {sectionsOf(sections, true, !!row)}
      {papersOf(
        m.adm_sheet_papers_later(),
        wave.laterDocuments,
        wave.form?.ownPapers,
        row?.seen ?? [],
      )}
      {statements.map(({ title, text }, at) => {
        const agreed = row?.agreements.find(({ statement }) => statement === at + 1);
        return (
          <section key={title} className="break-inside-avoid">
            {heading(title)}
            <p className="mt-2 whitespace-pre-line">{text}</p>
            <p className="mt-2">
              <Box ticked={!!agreed} />
              {agreed
                ? m.apply_statement_agreed_on({ date: formatDate(agreed.by.at) })
                : m.apply_statement_agree()}
            </p>
          </section>
        );
      })}
      {signature()}
    </>
  );
}

type Form = {
  school: string;
  wave: Asked;
  sections: readonly FormSection[];
  /** What the family wrote; without it every line is empty. */
  row?: Written;
};

/**
 * The whole form of a wave on paper: what a family writes now, then what it writes once the child has the seat. No
 * component: `PrintSheet` calls it in the language of the wave, and a component would render after that.
 */
export function formPaper({ school, wave, sections, row }: Form) {
  const filled = !!row;
  return (
    <>
      {heading(m.adm_child())}
      {linesOf(childLines(row?.child), filled)}
      {heading(m.adm_guardian())}
      {linesOf(guardianLines(row?.guardian), filled)}
      {sectionsOf(sections, false, filled)}
      {papersOf(m.adm_sheet_papers(), wave.documents, wave.form?.ownPapers, row?.seen ?? [])}
      <p className="mt-6 break-inside-avoid">
        {!filled && <Box />}
        {m.apply_consent({ school })}
      </p>
      {signature()}
      {laterPart({ school, wave, sections, row })}
    </>
  );
}
