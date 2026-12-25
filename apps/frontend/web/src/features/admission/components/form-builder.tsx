import type {
  FormCatalogue,
  Intake,
  SchoolQuestion,
  SharedForm,
} from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Accordion } from "@cendekia/ui/components/accordion";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { type ReactNode, useState } from "react";

import { labelOf } from "~/lib/biodata";

import {
  amount,
  asked,
  draftOf,
  type FormDraft,
  mostOwnPapers,
  mostQuestions,
  mostStatements,
  presetName,
  type When,
  whenAsked,
} from "../model/form-plan";
import { paperKeys, paperName, waveName } from "../model/intake";

type Props = {
  catalogue: FormCatalogue;
  /** Waves whose form may be taken over. */
  waves: readonly Intake[];
  /** Forms the office of the foundation shares. */
  shared: readonly SharedForm[];
  draft: FormDraft;
  /** What the draft started from, when it is a new one. */
  start?: string | undefined;
  onChange: (draft: FormDraft) => void;
};

/** What the wave asks: a usual form to start from, then every question and paper with its moment. */
export function FormBuilder({ catalogue, waves, shared, draft, start, onChange }: Props) {
  const [source, setSource] = useState(start);
  const papers = Object.values(draft.papers).concat(draft.ownPapers.map(({ when }) => when));
  return (
    <>
      <Field label={m.adm_form_start()} hint={m.adm_form_start_hint()}>
        <Select
          value={source ?? ""}
          placeholder={m.adm_form_as_is()}
          onValueChange={(value) => {
            const from =
              catalogue.presets.find(({ key }) => key === value) ??
              [...shared, ...waves].find(({ id }) => id === value);
            if (!from) return;
            setSource(value);
            onChange(draftOf(from));
          }}
          options={[
            ...catalogue.presets.map(({ key }) => ({ value: key, label: presetName(key) })),
            ...shared.map((form) => ({
              value: form.id,
              label: m.adm_form_from_shared({ wave: waveName(form), school: form.schoolName }),
            })),
            ...waves.map((wave) => ({
              value: wave.id,
              label: m.adm_form_from_wave({ wave: waveName(wave) }),
            })),
          ]}
        />
      </Field>
      <Accordion
        className="rounded-xl border"
        items={[
          {
            value: "asks",
            title: m.adm_form_questions(),
            meta: amount(draft.asks),
            content: <Asks parts={catalogue.parts} draft={draft} onChange={onChange} />,
          },
          {
            value: "questions",
            title: m.adm_form_own_questions(),
            meta: amount(draft.questions),
            content: <Questions draft={draft} onChange={onChange} />,
          },
          {
            value: "papers",
            title: m.adm_form_papers(),
            meta: amount(papers.map((when) => ({ later: when === "later" }))),
            content: <Papers draft={draft} onChange={onChange} />,
          },
          {
            value: "statements",
            title: m.adm_statements(),
            meta: draft.statements.length
              ? m.adm_statements_count({ count: draft.statements.length })
              : m.adm_form_none_asked(),
            content: <Statements draft={draft} onChange={onChange} />,
          },
        ]}
      />
    </>
  );
}

const moments = (): { value: When; label: string }[] => [
  { value: "now", label: m.adm_when_now() },
  { value: "later", label: m.adm_when_later() },
];

function WhenSelect({
  of,
  value,
  onChange,
}: {
  of: string;
  value: When;
  onChange: (when: When) => void;
}) {
  return (
    <Select
      className="w-44 shrink-0 max-sm:flex-1"
      aria-label={m.adm_when_of({ question: of })}
      value={value}
      onValueChange={(next) => onChange(next as When)}
      options={[{ value: "never", label: m.adm_when_never() }, ...moments()]}
    />
  );
}

function Row({ name, children }: { name: string; children: ReactNode }) {
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 py-2.5 text-foreground">
      <span className="min-w-0 flex-1 basis-full sm:basis-0">{name}</span>
      {children}
    </li>
  );
}

function Must({
  of,
  value,
  disabled,
  onChange,
}: {
  of: string;
  value: boolean;
  disabled?: boolean;
  onChange: (required: boolean) => void;
}) {
  return (
    <label className="flex min-h-9 items-center gap-2 pointer-coarse:min-h-11">
      <Checkbox
        aria-label={m.adm_must_of({ question: of })}
        checked={value}
        disabled={disabled}
        onCheckedChange={(on) => onChange(on === true)}
      />
      {m.adm_must()}
    </label>
  );
}

type Editing = { draft: FormDraft; onChange: (draft: FormDraft) => void };

/** The catalogue is long, so it shows one part at a time. */
function Asks({ parts, draft, onChange }: Editing & { parts: FormCatalogue["parts"] }) {
  const [key, setKey] = useState(parts[0]?.key ?? "");
  const part = parts.find((one) => one.key === key);
  return (
    <div className="flex flex-col gap-2">
      <Field label={m.adm_form_part()} className="text-foreground">
        <Select
          value={key}
          onValueChange={setKey}
          options={parts.map((one) => ({
            value: one.key,
            label: labelOf(one),
            hint: m.adm_form_part_asked({
              count: draft.asks.filter((ask) => ask.part === one.key).length,
            }),
          }))}
        />
      </Field>
      <ul className="divide-y">
        {part?.fields.map((field) => {
          const { when, required } = whenAsked(draft, part.key, field.key);
          const set = (next: Partial<{ when: When; required: boolean }>) =>
            onChange(asked(draft, part.key, field.key, { when, required, ...next }));
          const name = labelOf(field);
          return (
            <Row key={field.key} name={name}>
              <WhenSelect of={name} value={when} onChange={(next) => set({ when: next })} />
              <Must
                of={name}
                value={required && when !== "never"}
                disabled={when === "never"}
                onChange={(next) => set({ required: next })}
              />
            </Row>
          );
        })}
      </ul>
    </div>
  );
}

const kinds: Record<SchoolQuestion["kind"], () => string> = {
  line: m.adm_kind_line,
  text: m.adm_kind_text,
  number: m.adm_kind_number,
  date: m.adm_kind_date,
  choice: m.adm_kind_choice,
};

function Questions({ draft, onChange }: Editing) {
  const { questions } = draft;
  type Question = (typeof questions)[number];
  const put = (next: Question[]) => onChange({ ...draft, questions: next });
  return (
    <div className="flex flex-col gap-4 text-foreground">
      {questions.map((question, at) => {
        const set = (next: Partial<Question>) => put(questions.with(at, { ...question, ...next }));
        const name = question.label || m.adm_question_number({ number: at + 1 });
        return (
          <fieldset
            key={question.id}
            aria-label={name}
            className="grid gap-3 rounded-lg bg-subtle p-4 sm:grid-cols-2"
          >
            <Field label={m.adm_question()} className="sm:col-span-2">
              <Input
                value={question.label}
                maxLength={120}
                onChange={(event) => set({ label: event.target.value })}
              />
            </Field>
            <Field label={m.adm_question_kind()}>
              <Select
                value={question.kind}
                onValueChange={(kind) => set({ kind: kind as Question["kind"] })}
                options={Object.entries(kinds).map(([value, label]) => ({
                  value,
                  label: label(),
                }))}
              />
            </Field>
            <Field label={m.adm_question_when()}>
              <Select
                value={question.later ? "later" : "now"}
                onValueChange={(when) => set({ later: when === "later" })}
                options={moments()}
              />
            </Field>
            {question.kind === "choice" && (
              <Field
                label={m.adm_question_choices()}
                hint={m.adm_question_choices_hint()}
                className="sm:col-span-2"
              >
                <Textarea
                  value={question.choices?.join("\n") ?? ""}
                  onChange={(event) => set({ choices: event.target.value.split("\n") })}
                />
              </Field>
            )}
            <div className="flex items-center justify-between sm:col-span-2">
              <Must
                of={name}
                value={!!question.required}
                onChange={(required) => set({ required })}
              />
              <Remove of={name} onClick={() => put(questions.toSpliced(at, 1))} />
            </div>
          </fieldset>
        );
      })}
      <Button
        className="self-start"
        disabled={questions.length >= mostQuestions}
        onClick={() => put([...questions, { id: crypto.randomUUID(), kind: "line", label: "" }])}
      >
        <PlusIcon aria-hidden />
        {m.adm_question_add()}
      </Button>
    </div>
  );
}

function Papers({ draft, onChange }: Editing) {
  const { papers, ownPapers } = draft;
  const put = (next: FormDraft["ownPapers"]) => onChange({ ...draft, ownPapers: next });
  return (
    <div className="flex flex-col gap-3 text-foreground">
      <ul className="divide-y">
        {paperKeys.map((key) => (
          <Row key={key} name={paperName(key)}>
            <WhenSelect
              of={paperName(key)}
              value={papers[key] ?? "never"}
              onChange={(when) => {
                const { [key]: _, ...rest } = papers;
                onChange({ ...draft, papers: when === "never" ? rest : { ...rest, [key]: when } });
              }}
            />
          </Row>
        ))}
        {ownPapers.map((paper, at) => {
          const name = paper.name || m.adm_paper_number({ number: at + 1 });
          return (
            <li key={paper.id} className="flex flex-wrap items-center gap-3 py-2.5">
              <Input
                className="min-w-0 flex-1 basis-full sm:basis-0"
                aria-label={m.adm_paper_name()}
                placeholder={m.adm_paper_name()}
                value={paper.name}
                maxLength={120}
                onChange={(event) =>
                  put(ownPapers.with(at, { ...paper, name: event.target.value }))
                }
              />
              <Select
                className="w-44 shrink-0 max-sm:flex-1"
                aria-label={m.adm_when_of({ question: name })}
                value={paper.when}
                onValueChange={(when) =>
                  put(ownPapers.with(at, { ...paper, when: when === "later" ? "later" : "now" }))
                }
                options={moments()}
              />
              <Remove of={name} onClick={() => put(ownPapers.toSpliced(at, 1))} />
            </li>
          );
        })}
      </ul>
      <Button
        className="self-start"
        disabled={ownPapers.length >= mostOwnPapers}
        onClick={() => put([...ownPapers, { id: crypto.randomUUID(), name: "", when: "now" }])}
      >
        <PlusIcon aria-hidden />
        {m.adm_paper_add()}
      </Button>
    </div>
  );
}

/** What a guardian agrees to when the child takes the seat. The school writes the words. */
function Statements({ draft, onChange }: Editing) {
  const { statements } = draft;
  type Statement = (typeof statements)[number];
  const put = (next: Statement[]) => onChange({ ...draft, statements: next });
  return (
    <div className="flex flex-col gap-4 text-foreground">
      <p className="text-muted-foreground">{m.adm_statements_about()}</p>
      {statements.map((statement, at) => {
        const set = (next: Partial<Statement>) =>
          put(statements.with(at, { ...statement, ...next }));
        const name = statement.title || m.adm_statement_number({ number: at + 1 });
        return (
          <fieldset
            key={statement.id}
            aria-label={name}
            className="flex flex-col gap-3 rounded-lg bg-subtle p-4"
          >
            <Field label={m.adm_statement_title()}>
              <Input
                value={statement.title}
                maxLength={120}
                onChange={(event) => set({ title: event.target.value })}
              />
            </Field>
            <Field label={m.adm_statement_text()}>
              <Textarea
                rows={4}
                value={statement.text}
                maxLength={3000}
                onChange={(event) => set({ text: event.target.value })}
              />
            </Field>
            <span className="self-end">
              <Remove of={name} onClick={() => put(statements.toSpliced(at, 1))} />
            </span>
          </fieldset>
        );
      })}
      <Button
        className="self-start"
        disabled={statements.length >= mostStatements}
        onClick={() => put([...statements, { id: crypto.randomUUID(), title: "", text: "" }])}
      >
        <PlusIcon aria-hidden />
        {m.adm_statement_add()}
      </Button>
    </div>
  );
}

function Remove({ of, onClick }: { of: string; onClick: () => void }) {
  return (
    <Button
      variant="ghost"
      size="icon"
      aria-label={m.adm_remove_of({ question: of })}
      onClick={onClick}
    >
      <TrashIcon aria-hidden />
    </Button>
  );
}
