import type { AffairsClass } from "@cendekia/api-client/affairs";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { CheckList } from "~/components/forms/check-list";

import { usePupils } from "../hooks/use-pupils";

function ClassField({
  classes,
  value,
  onChange,
}: {
  classes: readonly AffairsClass[];
  value: string;
  onChange: (id: string) => void;
}) {
  return (
    <Field label={m.aff_class()}>
      <Select
        value={value}
        onValueChange={onChange}
        placeholder={m.aff_pick_class()}
        options={classes.map(({ id, name }) => ({ value: id, label: name }))}
      />
    </Field>
  );
}

function Trouble({ failure, none }: { failure: Error | null; none: boolean }) {
  if (!failure && !none) return null;
  return (
    <p role="alert" className="text-sm text-destructive-ink">
      {failure ? errorMessage(failure) : m.aff_no_term()}
    </p>
  );
}

/** One pupil: first the class, then the name. Never the whole school in one list. */
export function PupilField({
  unit,
  start,
  onlyOpen = false,
  error,
  onChange,
}: {
  unit: string;
  /** The pupil a form starts from. */
  start?: { classId: string; studentId: string };
  /** Only classes whose records the person may open. */
  onlyOpen?: boolean;
  error?: string;
  onChange: (studentId: string) => void;
}) {
  const [classId, setClass] = useState(start?.classId ?? "");
  const [picked, pick] = useState(start?.studentId ?? "");
  const { classes, pupils, failure, none } = usePupils(unit, classId);
  const change = (id: string) => {
    pick(id);
    onChange(id);
  };
  return (
    <div className="flex flex-col gap-2">
      <div className="grid gap-5 sm:grid-cols-[1fr_2fr]">
        <ClassField
          classes={onlyOpen ? classes.filter(({ open }) => open) : classes}
          value={classId}
          onChange={(id) => {
            setClass(id);
            change("");
          }}
        />
        <Field label={m.aff_pupil()} error={error}>
          <SearchSelect
            name="studentId"
            required
            disabled={!classId}
            placeholder={m.aff_pick_pupil()}
            value={picked}
            onValueChange={change}
            options={pupils.map(({ id, name, nis }) => ({ value: id, label: name, hint: nis }))}
          />
        </Field>
      </div>
      <Trouble failure={failure} none={none} />
    </div>
  );
}

/** Pupils of any class, chosen class by class. */
export function PupilsField({
  unit,
  value,
  onChange,
}: {
  unit: string;
  value: readonly string[];
  onChange: (ids: string[]) => void;
}) {
  const [classId, setClass] = useState("");
  const { classes, pupils, failure, none } = usePupils(unit, classId);
  const here = pupils.map(({ id }) => id);
  const elsewhere = value.filter((id) => !here.includes(id));
  const className = classes.find(({ id }) => id === classId)?.name ?? "";
  const rest = here.some((id) => !value.includes(id));
  return (
    <div className="flex flex-col gap-3">
      <ClassField classes={classes} value={classId} onChange={setClass} />
      <Trouble failure={failure} none={none} />
      {pupils.length > 0 && (
        <CheckList
          label={m.aff_pupil()}
          options={pupils.map(({ id, name }) => ({ value: id, label: name }))}
          value={value.filter((id) => here.includes(id))}
          onChange={(ids) => onChange([...elsewhere, ...ids])}
        />
      )}
      <div className="flex min-h-9 flex-wrap items-center justify-between gap-2">
        <output className="text-sm font-medium tabular">
          {m.aff_chosen({ count: formatNumber(value.length) })}
        </output>
        {rest && (
          <Button type="button" onClick={() => onChange([...elsewhere, ...here])}>
            {m.aff_all_of_class({ name: className })}
          </Button>
        )}
      </div>
    </div>
  );
}
