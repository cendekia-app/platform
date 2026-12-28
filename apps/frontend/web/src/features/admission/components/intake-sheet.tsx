import type { Intake, IntakeOrder } from "@cendekia/api-client/admission";
import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery } from "@tanstack/react-query";
import { Fragment, useMemo, useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { type FormStep, StepDialog } from "~/components/forms/step-dialog";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { admissionApi, keys } from "../hooks/admission-api";
import { centralApi, centralKeys } from "../hooks/central-api";
import { text } from "../model/form";
import {
  amount,
  draftOf,
  type FormDraft,
  formGap,
  paperNames,
  planOf,
  statementTitles,
} from "../model/form-plan";
import { languages, orders } from "../model/intake";
import { stepNames, stepsFor } from "../model/steps";
import { FormBuilder } from "./form-builder";
import { StepsField } from "./steps-field";

const named = (rows: readonly { id: string; name: string }[] | undefined, id: string) =>
  rows?.find((row) => row.id === id)?.name;

/** The operator prepares a wave: for whom, when, how many seats and in what order. */
export function IntakeSheet({
  unit,
  wave,
  central,
  onSaved,
  onClose,
}: {
  unit: string;
  /** The draft to change; without one a new wave is made. */
  wave?: Intake;
  /** The foundation may keep a wave for its own pupils. */
  central: boolean;
  onSaved: (wave: Intake) => void;
  onClose: () => void;
}) {
  const { steps, choices, gradeId, ranked, own, draft, selection } = useIntakeForm(
    unit,
    wave,
    central,
  );
  const send = async (key: string, form: FormData) => {
    const gap = draft ? formGap(draft) : m.adm_form_not_read();
    if (gap || !draft) throw new FormError(gap ?? "");
    const track = text(form, "track");
    const information = text(form, "information");
    const plan = {
      name: text(form, "name"),
      schoolYearId: text(form, "schoolYearId"),
      gradeLevelId: text(form, "gradeLevelId"),
      opensOn: text(form, "opensOn"),
      endsOn: text(form, "endsOn"),
      seats: Number(text(form, "seats")),
      order: ranked,
      ...planOf(draft),
      steps: selection,
      ...(track ? { track } : {}),
      ...(information ? { information } : {}),
      ownPupils: own,
    };
    return wave ? admissionApi.change(unit, wave, plan) : admissionApi.prepare(unit, key, plan);
  };
  // A change is often one field, so the whole draft is on one page; only a new wave is led step by step.
  if (wave)
    return (
      <FormDialog
        wide
        title={m.adm_wave_edit()}
        description={m.adm_prepare_about()}
        submit={m.adm_save()}
        {...{ send, onSaved, onClose }}
      >
        {(errors, changed) =>
          steps.map(({ key, fields }) => <Fragment key={key}>{fields(errors, changed)}</Fragment>)
        }
      </FormDialog>
    );
  return (
    <StepDialog
      title={m.adm_prepare()}
      description={m.adm_prepare_about()}
      submit={m.adm_prepare_submit()}
      steps={steps}
      review={(form) => [
        { label: m.adm_wave_name(), value: text(form, "name") },
        ...(text(form, "track") ? [{ label: m.adm_track(), value: text(form, "track") }] : []),
        { label: m.adm_year(), value: named(choices.data?.years, text(form, "schoolYearId")) },
        { label: m.adm_grade(), value: named(choices.data?.grades, gradeId) },
        ...(central
          ? [
              {
                label: m.adm_audience(),
                value: own ? m.adm_audience_own() : m.adm_audience_everyone(),
              },
            ]
          : []),
        {
          label: m.adm_step_when(),
          value: m.adm_step_days({
            from: formatDate(new Date(text(form, "opensOn"))),
            to: formatDate(new Date(text(form, "endsOn"))),
          }),
        },
        { label: m.adm_seats(), value: text(form, "seats") },
        { label: m.adm_order(), value: orders[ranked].label() },
        { label: m.adm_steps(), value: stepNames(selection) },
        ...(draft ? formReview(draft) : []),
      ]}
      {...{ send, onSaved, onClose }}
    />
  );
}

function useChoices(unit: string) {
  return useQuery({
    queryKey: ["admission", unit, "choices"],
    queryFn: () => admissionApi.choices(unit),
  });
}
function useIntakeFields(wave: Intake | undefined) {
  const [edited, edit] = useState<FormDraft | undefined>(() => wave && draftOf(wave));
  const [gradeId, setGrade] = useState(wave?.gradeLevelId ?? "");
  const [order, setOrder] = useState<IntakeOrder>(wave?.order ?? "registered");
  const [own, setOwn] = useState(wave?.ownPupils ?? false);
  const [opensOn, setOpensOn] = useState(wave?.opensOn ?? "");
  return { edited, edit, gradeId, setGrade, order, setOrder, own, setOwn, opensOn, setOpensOn };
}
function useIntakeForm(unit: string, wave: Intake | undefined, central: boolean) {
  const { edited, edit, gradeId, setGrade, order, setOrder, own, setOwn, opensOn, setOpensOn } =
    useIntakeFields(wave);
  const [now] = useState(() => new Date());
  const today = formatIsoDate(now, {
    timeZone: asTimeZone(useQuery(unitZoneQuery(unit)).data),
  });
  const choices = useChoices(unit);
  const catalogue = useQuery({
    queryKey: ["admission", unit, "form-catalogue"],
    queryFn: () => admissionApi.catalogue(unit),
  });
  const waves = useQuery({ queryKey: keys.waves(unit), queryFn: () => admissionApi.waves(unit) });
  const shared = useQuery({
    queryKey: centralKeys.shared(unit),
    queryFn: () => centralApi.shared(unit),
    enabled: central,
  });
  // A new wave starts from the usual form of this kind of school (0059 FR-005).
  const presets = catalogue.data?.presets;
  const usual = presets?.find(({ suggested }) => suggested) ?? presets?.find(isPrimary);
  const usualDraft = useMemo(() => usual && draftOf(usual), [usual]);
  const draft = edited ?? usualDraft;
  // The law keeps tests and marks away from the youngest (0059 FR-015).
  const rule = catalogue.data?.untested;
  const untested = rule === "all" || (rule === "first" && choices.data?.grades[0]?.id === gradeId);
  const ranked = untested && order === "score" ? "registered" : order;
  const selection = stepsFor(draft?.steps ?? [], { untested, scored: ranked === "score" });
  const steps: FormStep[] = [
    audienceStep({ choices, gradeId, setGrade, wave, central, own, setOwn }),
    {
      key: "form",
      label: m.adm_step_form(),
      missing: () => (draft ? formGap(draft) : m.adm_form_not_read()),
      fields: (errors, changed) => (
        <>
          <ListState query={catalogue} explain={errorMessage}>
            {(all) =>
              draft && (
                <FormBuilder
                  catalogue={all}
                  waves={waves.data?.filter(({ id }) => id !== wave?.id) ?? []}
                  shared={shared.data ?? []}
                  draft={draft}
                  start={wave ? undefined : usual?.key}
                  onChange={(next) => {
                    changed();
                    edit(next);
                  }}
                />
              )
            }
          </ListState>
          <Field
            label={m.adm_information()}
            optional
            hint={m.adm_information_hint()}
            error={errors.information}
          >
            <Textarea name="information" maxLength={2000} defaultValue={wave?.information} />
          </Field>
          {draft && (
            <Field label={m.adm_language()} hint={m.adm_language_hint()}>
              <Select
                value={draft.language}
                onValueChange={(language) => {
                  changed();
                  edit({ ...draft, language: language === "en" ? "en" : "id" });
                }}
                options={Object.entries(languages).map(([value, label]) => ({
                  value,
                  label: label(),
                }))}
              />
            </Field>
          )}
        </>
      ),
    },
    seatStep({ opensOn, setOpensOn, today, wave, ranked, setOrder, untested, draft, edit }),
  ];
  return { steps, choices, gradeId, ranked, own, draft, selection };
}
function audienceStep({
  choices,
  gradeId,
  setGrade,
  wave,
  central,
  own,
  setOwn,
}: {
  choices: ReturnType<typeof useChoices>;
  gradeId: string;
  setGrade: (id: string) => void;
  wave: Intake | undefined;
  central: boolean;
  own: boolean;
  setOwn: (next: boolean) => void;
}): FormStep {
  return {
    key: "for",
    label: m.adm_step_for(),
    missing: () => (gradeId ? undefined : m.adm_grade_pick()),
    fields: (errors, changed) => (
      <>
        <Field label={m.adm_wave_name()} error={errors.name}>
          <Input
            name="name"
            required
            maxLength={80}
            placeholder={m.adm_wave_name_example()}
            defaultValue={wave?.name}
          />
        </Field>
        <Field label={m.adm_track()} optional hint={m.adm_track_hint()} error={errors.track}>
          <Input
            name="track"
            maxLength={60}
            placeholder={m.adm_track_example()}
            defaultValue={wave?.track}
          />
        </Field>
        <ListState
          query={choices}
          explain={errorMessage}
          empty={
            choices.data && (!choices.data.years.length || !choices.data.grades.length) ? (
              <p className="text-sm text-muted-foreground">{m.adm_no_structure()}</p>
            ) : undefined
          }
        >
          {({ years, grades }) => (
            <div className="grid gap-5 sm:grid-cols-2">
              <Field label={m.adm_year()} error={errors.schoolYearId}>
                <Select
                  name="schoolYearId"
                  required
                  defaultValue={wave?.schoolYearId ?? years[0]?.id}
                  onValueChange={changed}
                  options={years.map(({ id, name }) => ({ value: id, label: name }))}
                />
              </Field>
              <Field label={m.adm_grade()} error={errors.gradeLevelId}>
                <Select
                  name="gradeLevelId"
                  required
                  placeholder={m.adm_grade_pick()}
                  value={gradeId}
                  onValueChange={(id) => {
                    changed();
                    setGrade(id);
                  }}
                  options={grades.map(({ id, name }) => ({ value: id, label: name }))}
                />
              </Field>
            </div>
          )}
        </ListState>
        {central && (
          <AudienceField
            own={own}
            onChange={(next) => {
              changed();
              setOwn(next);
            }}
          />
        )}
      </>
    ),
  };
}
function seatStep({
  opensOn,
  setOpensOn,
  today,
  wave,
  ranked,
  setOrder,
  untested,
  draft,
  edit,
}: {
  opensOn: string;
  setOpensOn: (day: string) => void;
  today: string;
  wave: Intake | undefined;
  ranked: IntakeOrder;
  setOrder: (order: IntakeOrder) => void;
  untested: boolean;
  draft: FormDraft | undefined;
  edit: (draft: FormDraft) => void;
}): FormStep {
  return {
    key: "seats",
    label: m.adm_step_seats(),
    fields: (errors, changed) => (
      <>
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label={m.adm_opens_on()} error={errors.opensOn}>
            <DatePicker
              name="opensOn"
              required
              value={opensOn}
              onChange={(date) => {
                changed();
                setOpensOn(date);
              }}
            />
          </Field>
          <Field label={m.adm_ends_on()} error={errors.endsOn}>
            <DatePicker
              name="endsOn"
              required
              min={opensOn > today ? opensOn : today}
              defaultValue={wave?.endsOn}
              onChange={changed}
            />
          </Field>
          <Field label={m.adm_seats()} error={errors.seats}>
            <Input
              name="seats"
              required
              inputMode="numeric"
              maxLength={4}
              pattern="[1-9][0-9]{0,2}|1[0-9]{3}|2000"
              title={m.adm_seats_invalid()}
              defaultValue={wave?.seats}
            />
          </Field>
        </div>
        <Field label={m.adm_order()}>
          <ChoiceGroup
            value={ranked}
            onValueChange={(value) => {
              changed();
              setOrder(value as IntakeOrder);
            }}
          >
            {(Object.keys(orders) as IntakeOrder[]).map((key) => (
              <ChoiceItem key={key} value={key} disabled={untested && key === "score"}>
                <span className="block font-medium">{orders[key].label()}</span>
                <span className="block text-muted-foreground">
                  {untested && key === "score" ? m.adm_order_score_first() : orders[key].hint()}
                </span>
              </ChoiceItem>
            ))}
          </ChoiceGroup>
        </Field>
        {draft && (
          <StepsField
            steps={draft.steps}
            scored={ranked === "score"}
            untested={untested}
            onChange={(steps) => {
              changed();
              edit({ ...draft, steps });
            }}
          />
        )}
      </>
    ),
  };
}

const isPrimary = ({ key }: { key: string }) => key === "primary";

function formReview(draft: FormDraft) {
  const { form, documents, laterDocuments } = planOf(draft);
  const papers = (ids: typeof documents) =>
    paperNames(ids, form.ownPapers) || m.adm_step_no_documents();
  return [
    { label: m.adm_language(), value: languages[draft.language]() },
    { label: m.adm_form_questions(), value: amount([...draft.asks, ...draft.questions]) },
    { label: m.adm_documents(), value: papers(documents) },
    { label: m.adm_documents_later(), value: papers(laterDocuments) },
    { label: m.adm_statements(), value: statementTitles(form.statements) },
  ];
}

/** Whether every family may apply, or only pupils of the foundation (spec 0057 FR-001). */
function AudienceField({ own, onChange }: { own: boolean; onChange: (own: boolean) => void }) {
  return (
    <Field label={m.adm_audience()}>
      <ChoiceGroup
        value={own ? "foundation" : "everyone"}
        onValueChange={(value) => onChange(value === "foundation")}
      >
        <ChoiceItem value="everyone">
          <span className="block font-medium">{m.adm_audience_everyone()}</span>
          <span className="block text-muted-foreground">{m.adm_audience_everyone_hint()}</span>
        </ChoiceItem>
        <ChoiceItem value="foundation">
          <span className="block font-medium">{m.adm_audience_own()}</span>
          <span className="block text-muted-foreground">{m.adm_audience_own_hint()}</span>
        </ChoiceItem>
      </ChoiceGroup>
    </Field>
  );
}
