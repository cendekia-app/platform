import type {
  AskedField,
  FormCatalogue,
  FormPlan,
  FormSection,
  FormStatement,
  Intake,
  IntakeDocumentsItem,
  SchoolQuestion,
  SelectionStep,
} from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";

import { labelOf } from "~/lib/biodata";

import { type Paper, paperKeys, paperName } from "./intake";

/** When a wave asks something: not at all, on the registration form, or once the family has a seat. */
export type When = "never" | "now" | "later";

type OwnPaper = { id: string; name: string; when: "now" | "later" };
/** What a wave asks while the operator works on it. The papers a school names itself carry their own moment. */
export type FormDraft = {
  asks: AskedField[];
  questions: (SchoolQuestion & { id: string })[];
  papers: Partial<Record<Paper, "now" | "later">>;
  ownPapers: OwnPaper[];
  /** What the guardian agrees to when the child takes the seat. */
  statements: (FormStatement & { id: string })[];
  steps: readonly SelectionStep[];
  /** Of the pages and sheets for families. */
  language: NonNullable<Intake["language"]>;
};
type Source = {
  form?: FormPlan | undefined;
  documents: readonly IntakeDocumentsItem[];
  laterDocuments?: readonly IntakeDocumentsItem[] | undefined;
  /** A preset names its steps, a wave also says how much each counts. */
  steps?: readonly (SelectionStep | SelectionStep["kind"])[] | undefined;
  language?: Intake["language"];
};

const places = ["own_a", "own_b", "own_c", "own_d", "own_e"] as const;
export const mostOwnPapers = places.length;
export const mostQuestions = 20;
export const mostStatements = 8;
const none: FormPlan = { asks: [], questions: [], ownPapers: [] };

const withId = <T extends object>(one: T) => Object.assign({}, one, { id: crypto.randomUUID() });

/** A preset or the form of another wave, ready to change. */
export function draftOf({
  form = none,
  documents,
  laterDocuments = [],
  steps = [],
  language = "id",
}: Source): FormDraft {
  const papers: FormDraft["papers"] = {};
  for (const key of paperKeys)
    if (documents.includes(key)) papers[key] = "now";
    else if (laterDocuments.includes(key)) papers[key] = "later";
  return {
    asks: form.asks,
    questions: form.questions.map(withId),
    papers,
    statements: (form.statements ?? []).map(withId),
    language,
    steps: steps.map((step) => (typeof step === "string" ? { kind: step } : step)),
    ownPapers: form.ownPapers.map((name, at) => ({
      id: crypto.randomUUID(),
      name,
      when: laterDocuments.includes(places[at]!) ? "later" : "now",
    })),
  };
}

const lines = (choices: readonly string[] = []) => choices.map((c) => c.trim()).filter(Boolean);

/** The draft as the server takes it. */
export function planOf({ asks, questions, papers, ownPapers, statements, language }: FormDraft) {
  const at = (when: "now" | "later"): IntakeDocumentsItem[] => [
    ...paperKeys.filter((key) => papers[key] === when),
    ...places.filter((_, n) => ownPapers[n]?.when === when),
  ];
  return {
    form: {
      asks,
      questions: questions.map(({ kind, label, choices, later, required }): SchoolQuestion => ({
        kind,
        label: label.trim(),
        ...(kind === "choice" ? { choices: lines(choices) } : {}),
        ...(later ? { later } : {}),
        ...(required ? { required } : {}),
      })),
      ownPapers: ownPapers.map(({ name }) => name.trim()),
      statements: statements.map(({ title, text }) => ({ title: title.trim(), text: text.trim() })),
    },
    language,
    documents: at("now"),
    laterDocuments: at("later"),
  };
}

export function whenAsked({ asks }: FormDraft, part: string, field: string) {
  const ask = asks.find((one) => one.part === part && one.field === field);
  const when: When = ask ? (ask.later ? "later" : "now") : "never";
  return { when, required: !!ask?.required };
}

export function asked(
  draft: FormDraft,
  part: string,
  field: string,
  { when, required }: { when: When; required: boolean },
): FormDraft {
  const asks = draft.asks.filter((one) => one.part !== part || one.field !== field);
  if (when !== "never")
    asks.push({
      part,
      field,
      ...(when === "later" ? { later: true } : {}),
      ...(required ? { required } : {}),
    });
  return { ...draft, asks };
}

/** How much a list of questions asks, in one line. */
export function amount(rows: readonly { later?: boolean }[]) {
  const later = rows.filter((row) => row.later).length;
  return rows.length
    ? m.adm_form_amount({ now: rows.length - later, later })
    : m.adm_form_none_asked();
}

/** The first thing the server would refuse, in words the operator can act on. */
export function formGap({ questions, ownPapers, statements }: FormDraft): string | undefined {
  if (questions.some(({ label }) => !label.trim())) return m.adm_question_unnamed();
  const open = questions.find(
    ({ kind, choices }) => kind === "choice" && new Set(lines(choices)).size < 2,
  );
  if (open) return m.adm_question_choices_few({ question: open.label });
  if (ownPapers.some(({ name }) => !name.trim())) return m.adm_paper_unnamed();
  if (statements.some(({ title, text }) => !title.trim() || !text.trim()))
    return m.adm_statement_empty();
  return undefined;
}

/** The parts of the form with only the questions this wave asks, still without answers. */
export function wantedSections(
  { form = none }: Pick<Intake, "form">,
  { parts }: Pick<FormCatalogue, "parts">,
): FormSection[] {
  const own = form.questions.map((question, at): FormSection["fields"][number] => ({
    ...question,
    key: String(at),
    labelEn: question.label,
    later: !!question.later,
    required: !!question.required,
    choices: question.choices?.map((label) => ({ key: label, label, labelEn: label })) ?? [],
    min: 0,
    max: 0,
  }));
  return [
    ...parts.map((part) => ({
      ...part,
      fields: part.fields.flatMap((field) => {
        const ask = form.asks.find((one) => one.part === part.key && one.field === field.key);
        return ask ? [{ ...field, later: !!ask.later, required: !!ask.required }] : [];
      }),
    })),
    {
      key: "own",
      label: m.adm_sheet_own(),
      labelEn: m.adm_sheet_own(),
      sensitive: false,
      needsAgreement: false,
      agreed: false,
      hidden: false,
      answers: [],
      fields: own,
    },
  ].filter(({ fields }) => fields.length);
}

/** What a wave asks, by the names people read: every question now, and only the parts later. */
export function askedNames(wave: Pick<Intake, "form">, { parts }: Pick<FormCatalogue, "parts">) {
  const { asks, questions } = wave.form ?? none;
  const has = (part: FormSection, field: string, later: boolean) =>
    asks.some((ask) => ask.part === part.key && ask.field === field && !!ask.later === later);
  const own = (later: boolean) =>
    questions.filter((question) => !!question.later === later).map(({ label }) => label);
  return {
    now: [
      ...parts.flatMap((part) =>
        part.fields.filter(({ key }) => has(part, key, false)).map((field) => labelOf(field)),
      ),
      ...own(false),
    ],
    later: [
      ...parts
        .filter((part) => part.fields.some(({ key }) => has(part, key, true)))
        .map((part) => labelOf(part)),
      ...own(true),
    ],
  };
}

export const paperNames = (
  keys: readonly IntakeDocumentsItem[],
  ownPapers: readonly string[] | undefined,
) => keys.map((key) => paperName(key, ownPapers)).join(", ");

export const statementTitles = (statements: readonly FormStatement[] = []) =>
  statements.map(({ title }) => title).join(", ") || m.adm_form_none_asked();

const presets: Record<FormCatalogue["presets"][number]["key"], () => string> = {
  preschool: m.adm_preset_preschool,
  primary: m.adm_preset_primary,
  lower_secondary: m.adm_preset_lower_secondary,
  upper_secondary: m.adm_preset_upper_secondary,
  vocational: m.adm_preset_vocational,
  boarding: m.adm_preset_boarding,
  diniyah: m.adm_preset_diniyah,
  non_formal: m.adm_preset_non_formal,
  inclusive: m.adm_preset_inclusive,
  international: m.adm_preset_international,
};
export const presetName = (key: keyof typeof presets) => presets[key]();

/** The questions still without an answer, by name. `missing` holds "part.field" as the server names them. */
export const missingNames = (sections: readonly FormSection[], missing: readonly string[]) =>
  sections.flatMap((section) =>
    section.fields
      .filter(({ key }) => missing.includes(`${section.key}.${key}`))
      .map((field) => labelOf(field)),
  );
