import type { Activity, ClassReport, ReportEntry, ReportPupil } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { CaretLeftIcon, CaretRightIcon, PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormSheet } from "~/components/forms/form-sheet";
import { TapChoice } from "~/components/forms/tap-choice";
import { type Manners, manners, markWords, type Mark } from "~/lib/diniyah";
import { formText } from "~/lib/form-text";

import { gradingApi } from "../hooks/grading-api";
import { isCounted, parseMeasure } from "../model/report";

const days = "[0-9]|[1-9][0-9]|1[0-9]{2}|200";
const measure = "[0-9]{1,3}([,.][0-9])?";
type Days = { sick: string; excused: string; unexcused: string };
type Errors = Readonly<Record<string, string>>;
type Row = Activity & { key: string };

const count = (away: Days, name: keyof Days) =>
  away[name].trim() ? { [name]: Number(away[name]) } : {};

/** What only the homeroom teacher knows about one pupil; saving moves on to the next one. */
export function EntrySheet({
  unit,
  report,
  index,
  onGo,
  onSaved,
  onClose,
}: {
  unit: string;
  report: ClassReport;
  index: number;
  onGo: (index: number) => void;
  onSaved: (report: ClassReport) => void;
  onClose: () => void;
}) {
  const pupil = report.items[index];
  const [away, setAway] = useState<Days>({
    sick: String(pupil?.sick ?? ""),
    excused: String(pupil?.excused ?? ""),
    unexcused: String(pupil?.unexcused ?? ""),
  });
  const [rows, setRows] = useState<Row[]>(() =>
    (pupil?.activities ?? []).map((a) => Object.assign({ key: crypto.randomUUID() }, a)),
  );
  const [marks, setMarks] = useState<Manners>(() =>
    Object.fromEntries(manners.flatMap(({ key }) => (pupil?.[key] ? [[key, pupil[key]]] : []))),
  );
  const [touched, touch] = useState(false);
  if (!pupil) return null;
  const last = index === report.items.length - 1;
  const offer = !isCounted(pupil) && !touched ? pupil.register : undefined;

  function entry(form: FormData): ReportEntry {
    const height = parseMeasure(formText(form, "height"));
    const weight = parseMeasure(formText(form, "weight"));
    return {
      studentId: pupil?.studentId ?? "",
      ...count(away, "sick"),
      ...count(away, "excused"),
      ...count(away, "unexcused"),
      ...marks,
      note: formText(form, "note"),
      cocurricular: formText(form, "cocurricular"),
      activities: rows.map(({ key }) => ({
        name: formText(form, `${key}-name`),
        remark: formText(form, `${key}-remark`),
      })),
      ...(height === undefined ? {} : { height }),
      ...(weight === undefined ? {} : { weight }),
    };
  }

  return (
    <FormSheet
      wide
      title={pupil.name}
      description={m.rep_entry_about({
        position: formatNumber(index + 1),
        all: formatNumber(report.items.length),
      })}
      submit={last ? m.rep_save() : m.rep_save_next()}
      send={(_, form) => gradingApi.saveEntries(unit, report, [entry(form)])}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, notify) => {
        const changed = () => {
          touch(true);
          notify();
        };
        return (
          // Every field reports here, so moving to another pupil is only offered while nothing is typed.
          <div className="contents" onInput={() => touch(true)}>
            <div className="flex gap-2 *:flex-1 sm:*:flex-none">
              <Button size="sm" disabled={index === 0 || touched} onClick={() => onGo(index - 1)}>
                <CaretLeftIcon aria-hidden />
                {m.pupil_prev()}
              </Button>
              <Button size="sm" disabled={last || touched} onClick={() => onGo(index + 1)}>
                {m.pupil_next()}
                <CaretRightIcon aria-hidden />
              </Button>
            </div>
            <AbsenceFields
              away={away}
              offer={offer}
              errors={errors}
              onChange={(next) => {
                changed();
                setAway(next);
              }}
            />
            {report.diniyah && (
              <MannerFields
                value={marks}
                onChange={(next) => {
                  changed();
                  setMarks(next);
                }}
              />
            )}
            <Field label={m.rep_note()} hint={m.rep_note_hint()} optional>
              <Textarea name="note" maxLength={1000} defaultValue={pupil.note} />
            </Field>
            <Field label={m.rep_cocurricular()} hint={m.rep_cocurricular_hint()} optional>
              <Textarea name="cocurricular" maxLength={1000} defaultValue={pupil.cocurricular} />
            </Field>
            <Activities
              rows={rows}
              errors={errors}
              onChange={(next) => {
                changed();
                setRows(next);
              }}
            />
            <GrowthFields pupil={pupil} errors={errors} />
          </div>
        );
      }}
    </FormSheet>
  );
}

function AbsenceFields({
  away,
  offer,
  errors,
  onChange,
}: {
  away: Days;
  offer: ReportPupil["register"];
  errors: Errors;
  onChange: (next: Days) => void;
}) {
  return (
    <fieldset className="flex flex-col gap-3">
      <legend className="mb-3 text-sm font-semibold">{m.rep_absence()}</legend>
      {offer && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-md bg-subtle px-3 py-2.5 text-sm">
          <span className="min-w-48 flex-1">{m.rep_register_offer(offer)}</span>
          <Button
            size="sm"
            onClick={() => {
              onChange({
                sick: String(offer.sick),
                excused: String(offer.excused),
                unexcused: String(offer.unexcused),
              });
            }}
          >
            {m.rep_register_use()}
          </Button>
        </div>
      )}
      <div className="grid grid-cols-3 items-end gap-3">
        {(
          [
            ["sick", m.rep_sick()],
            ["excused", m.rep_excused()],
            ["unexcused", m.rep_unexcused()],
          ] as const
        ).map(([name, label]) => (
          <Field key={name} label={label} error={errors[name]}>
            <Input
              name={name}
              inputMode="numeric"
              maxLength={3}
              pattern={days}
              title={m.rep_days_invalid()}
              className="tabular"
              value={away[name]}
              onChange={(event) => onChange({ ...away, [name]: event.target.value })}
            />
          </Field>
        ))}
      </div>
    </fieldset>
  );
}

function GrowthFields({ pupil, errors }: { pupil: ReportPupil; errors: Errors }) {
  return (
    <fieldset>
      <legend className="mb-3 text-sm font-semibold">{m.rep_growth()}</legend>
      <div className="grid grid-cols-2 items-start gap-3">
        {(
          [
            ["height", m.rep_height(), pupil.height],
            ["weight", m.rep_weight(), pupil.weight],
          ] as const
        ).map(([name, label, value]) => (
          <Field key={name} label={label} error={errors[name]} optional>
            <Input
              name={name}
              inputMode="decimal"
              maxLength={5}
              pattern={measure}
              title={m.rep_growth_invalid()}
              className="tabular"
              defaultValue={value === undefined ? "" : formatNumber(value)}
            />
          </Field>
        ))}
      </div>
    </fieldset>
  );
}

const markOptions = (Object.keys(markWords) as Mark[]).map((value) => ({
  value,
  label: markWords[value](),
}));

/** The three words an MDT report book asks for (spec 0062 FR-010). */
const MannerFields = ({
  value,
  onChange,
}: {
  value: Manners;
  onChange: (value: Manners) => void;
}) => (
  <div className="flex flex-col gap-4">
    {manners.map(({ key, label }) => (
      <TapChoice
        key={key}
        label={label()}
        options={markOptions}
        value={value[key]}
        onChange={(mark) => {
          const { [key]: _, ...rest } = value;
          onChange(mark ? { ...rest, [key]: mark } : rest);
        }}
      />
    ))}
  </div>
);

function Activities({
  rows,
  errors,
  onChange,
}: {
  rows: Row[];
  errors: Readonly<Record<string, string>>;
  onChange: (rows: Row[]) => void;
}) {
  return (
    <fieldset className="flex flex-col gap-3">
      <legend className="mb-3 text-sm font-semibold">{m.rep_activities()}</legend>
      {rows.map(({ key, name, remark }, index) => (
        <div
          key={key}
          className="grid grid-cols-[minmax(0,1fr)_auto] items-end gap-x-2 gap-y-3 rounded-lg p-3 ring-1 ring-border sm:grid-cols-[minmax(0,2fr)_minmax(0,3fr)_auto]"
        >
          <Field label={m.rep_activity_name()} error={errors[`${key}-name`]}>
            <Input
              name={`${key}-name`}
              required
              maxLength={60}
              pattern=".*\S.*"
              defaultValue={name}
            />
          </Field>
          <Button
            variant="ghost"
            size="icon"
            className="sm:order-last"
            aria-label={m.rep_activity_remove({ n: index + 1 })}
            onClick={() => onChange(rows.filter((row) => row.key !== key))}
          >
            <TrashIcon aria-hidden />
          </Button>
          <Field
            label={m.rep_activity_remark()}
            className="max-sm:col-span-2"
            error={errors[`${key}-remark`]}
          >
            <Input name={`${key}-remark`} maxLength={200} defaultValue={remark} />
          </Field>
        </div>
      ))}
      {rows.length < 6 && (
        <Button
          className="self-start"
          onClick={() => onChange([...rows, { key: crypto.randomUUID(), name: "", remark: "" }])}
        >
          <PlusIcon aria-hidden />
          {m.rep_activity_add()}
        </Button>
      )}
    </fieldset>
  );
}
