import type { PupilGroups, Timetable } from "@cendekia/api-client/academic";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

import { keys, timetableApi } from "../hooks/timetable-api";
import { divisionsWith, draftOf, type DivisionDraft, type GroupDraft } from "../model/groups";

const nobody = "none";
const blank = (teachingId: string, staffId: string): GroupDraft => ({
  key: crypto.randomUUID(),
  name: "",
  teachingId,
  staffId,
});

/** One division of a class: its groups with their subject and teacher, then the group of each pupil. */
export function DivisionDialog({
  unit,
  schoolYearId,
  read,
  division,
  subjects,
  onSaved,
  onClose,
}: {
  unit: string;
  schoolYearId: string;
  read: PupilGroups;
  division: PupilGroups["divisions"][number] | undefined;
  subjects: Timetable["teaching"];
  onSaved: (removed: boolean) => void;
  onClose: () => void;
}) {
  const staff = useQuery({
    queryKey: keys.staff(unit),
    queryFn: () => timetableApi.staff(unit),
  });
  const [removing, remove] = useState(false);
  const [draft, setDraft] = useState<DivisionDraft>(() => {
    if (division) return draftOf(division);
    const first = () => blank(subjects[0]?.id ?? "", subjects[0]?.staffId ?? "");
    return { name: "", groups: [first(), first()], of: {} };
  });
  return (
    <FormDialog
      wide
      title={division ? m.pg_edit_of({ name: division.name }) : m.pg_add()}
      description={removing ? m.pg_remove_hint() : m.pg_dialog_hint()}
      submit={removing ? m.pg_remove() : m.pg_save()}
      send={() =>
        timetableApi.saveGroups(unit, read, {
          schoolYearId,
          divisions: divisionsWith(read, division?.id, removing ? undefined : draft),
        })
      }
      onSaved={() => onSaved(removing)}
      onClose={onClose}
    >
      {(errors, changed) => {
        const set = (next: Partial<DivisionDraft>) => {
          changed();
          setDraft((now) => ({ ...now, ...next }));
        };
        const setGroup = (key: string, next: Partial<GroupDraft>) =>
          set({ groups: draft.groups.map((g) => (g.key === key ? { ...g, ...next } : g)) });
        if (removing)
          return (
            <Button type="button" variant="ghost" onClick={() => remove(false)}>
              {m.tt_back()}
            </Button>
          );
        return (
          <>
            {staff.isError && (
              <p role="alert" className="text-sm text-destructive-ink">
                {errorMessage(staff.error)}
              </p>
            )}
            <Field label={m.pg_name()} hint={m.pg_name_hint()} error={errors.name}>
              <Input
                name="name"
                required
                minLength={2}
                maxLength={40}
                value={draft.name}
                onChange={(event) => set({ name: event.target.value })}
              />
            </Field>
            {draft.groups.map((group, index) => (
              <GroupFields
                key={group.key}
                group={group}
                number={index + 1}
                subjects={subjects}
                staff={staff.data ?? []}
                onChange={(next) => setGroup(group.key, next)}
                {...(draft.groups.length > 2
                  ? { onRemove: () => set({ groups: draft.groups.filter((g) => g !== group) }) }
                  : {})}
              />
            ))}
            {draft.groups.length < 10 && (
              <Button
                type="button"
                onClick={() => {
                  const last = draft.groups.at(-1);
                  set({
                    groups: [...draft.groups, blank(last?.teachingId ?? "", last?.staffId ?? "")],
                  });
                }}
              >
                {m.pg_add_group()}
              </Button>
            )}
            <Members pupils={read.pupils} draft={draft} onChange={(of) => set({ of })} />
            {division && (
              <Button type="button" variant="ghost" onClick={() => remove(true)}>
                {m.pg_remove()}
              </Button>
            )}
          </>
        );
      }}
    </FormDialog>
  );
}

function GroupFields({
  group,
  number,
  subjects,
  staff,
  onChange,
  onRemove,
}: {
  group: GroupDraft;
  number: number;
  subjects: Timetable["teaching"];
  staff: readonly { id: string; name: string }[];
  onChange: (next: Partial<GroupDraft>) => void;
  onRemove?: () => void;
}) {
  const label = m.pg_group_number({ number: formatNumber(number) });
  return (
    <fieldset className="flex flex-col gap-3 rounded-md border p-3">
      <legend className="px-1 font-medium">{label}</legend>
      <Field label={m.pg_group_name()}>
        <Input
          name={`group-${group.key}`}
          required
          maxLength={40}
          value={group.name}
          onChange={(event) => onChange({ name: event.target.value })}
        />
      </Field>
      <Field label={m.pg_subject()} {...(group.id ? { hint: m.pg_subject_fixed() } : {})}>
        <Select
          {...(group.id ? { disabled: true } : {})}
          value={group.teachingId}
          onValueChange={(teachingId) =>
            onChange({
              teachingId,
              staffId: subjects.find((t) => t.id === teachingId)?.staffId ?? group.staffId,
            })
          }
          options={subjects.map((t) => ({ value: t.id, label: t.subjectName }))}
        />
      </Field>
      <Field label={m.tt_teacher()}>
        <Select
          value={group.staffId}
          onValueChange={(staffId) => onChange({ staffId })}
          options={staff.map((s) => ({ value: s.id, label: s.name }))}
        />
      </Field>
      {onRemove && (
        <Button type="button" variant="ghost" size="sm" onClick={onRemove}>
          {m.pg_remove_group({ name: group.name.trim() || label })}
        </Button>
      )}
    </fieldset>
  );
}

function Members({
  pupils,
  draft,
  onChange,
}: {
  pupils: PupilGroups["pupils"];
  draft: DivisionDraft;
  onChange: (of: DivisionDraft["of"]) => void;
}) {
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-2 font-medium">{m.pg_members()}</legend>
      {pupils.map((pupil) => (
        <div key={pupil.id} className="flex flex-wrap items-center justify-between gap-2">
          <span className="min-w-0 text-sm wrap-anywhere">{pupil.name}</span>
          <Select
            aria-label={m.pg_group_of({ name: pupil.name })}
            className="w-44"
            value={
              draft.groups.some((g) => g.key === draft.of[pupil.id])
                ? (draft.of[pupil.id] ?? nobody)
                : nobody
            }
            onValueChange={(key) =>
              onChange({ ...draft.of, [pupil.id]: key === nobody ? "" : key })
            }
            options={[
              { value: nobody, label: m.pg_no_group() },
              ...draft.groups.map((g, i) => ({
                value: g.key,
                label: g.name.trim() || m.pg_group_number({ number: formatNumber(i + 1) }),
              })),
            ]}
          />
        </div>
      ))}
    </fieldset>
  );
}
