import type { ProgrammeHead, ProgrammeSaved } from "@cendekia/api-client/events";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { readClassMembers, readClasses } from "~/api/class-members";
import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { StepDialog } from "~/components/forms/step-dialog";
import { formText } from "~/lib/form-text";

import { events } from "../api/plans";

export function Attest({
  text,
  error,
  change,
}: {
  text: string;
  error?: string;
  change: () => void;
}) {
  return (
    <div>
      <label className="flex min-h-11 items-center gap-3 text-sm">
        <Checkbox name="confirm" required onCheckedChange={change} />
        {text}
      </label>
      {error && (
        <p role="alert" className="text-sm text-destructive-ink">
          {error}
        </p>
      )}
    </div>
  );
}

function usePermission(unit: string, today: string) {
  const [asked, ask] = useState("");
  const [student, choose] = useState("");
  const classes = useQuery({
    queryKey: ["class-pupils", unit, "classes"],
    queryFn: () => readClasses(unit, today),
  });
  const group = asked || classes.data?.items[0]?.id || "";
  const pupils = useQuery({
    queryKey: ["class-pupils", unit, "members", group],
    queryFn: () => readClassMembers(unit, classes.data?.semesterId ?? "", group),
    enabled: !!group,
    gcTime: 0,
  });
  const selected = pupils.data?.find((p) => p.studentId === student);
  const guardians = useQuery({
    queryKey: ["events", unit, "guardians", student],
    queryFn: () => events(unit).guardians(student),
    enabled: !!selected,
    gcTime: 0,
  });
  const current = guardians.data ?? [];
  return { ask, student, choose, classes, group, pupils, selected, guardians, current };
}
const nameOf = (people: { id: string; name: string }[], id: string) =>
  people.find((p) => p.id === id)?.name;

export function Permit({
  unit,
  head,
  today,
  onSaved,
  onClose,
}: {
  head: ProgrammeHead;
  unit: string;
  today: string;
  onSaved: (result: ProgrammeSaved) => void;
  onClose: () => void;
}) {
  const { ask, student, choose, classes, group, pupils, selected, guardians, current } =
    usePermission(unit, today);
  return (
    <StepDialog
      title={m.evs_permit()}
      submit={m.evs_enrol()}
      onSaved={onSaved}
      onClose={onClose}
      send={(key, form) => events(unit).save(head, key, { kind: "pupil", form })}
      steps={[
        {
          key: "pupil",
          label: m.evs_pupil(),
          missing: () => (selected ? undefined : m.gate_no_class_hint()),
          fields: (errors, changed) => (
            <ListState query={classes} explain={errorMessage}>
              {({ items }) =>
                items.length ? (
                  <>
                    <Field label={m.hlq_from_class()}>
                      <Select
                        value={group}
                        options={items.map((p) => ({ value: p.id, label: p.name }))}
                        onValueChange={(v) => {
                          ask(v);
                          choose("");
                          changed();
                        }}
                      />
                    </Field>
                    <ListState query={pupils} explain={errorMessage}>
                      {(rows) => (
                        <Field label={m.evs_pupil()} error={errors.studentId}>
                          <SearchSelect
                            name="studentId"
                            value={student}
                            required
                            options={rows.map((p) => ({
                              value: p.studentId,
                              label: p.studentName,
                            }))}
                            onValueChange={(v) => {
                              choose(v);
                              changed();
                            }}
                          />
                        </Field>
                      )}
                    </ListState>
                  </>
                ) : (
                  <p>{m.gate_no_class_hint()}</p>
                )
              }
            </ListState>
          ),
        },
        {
          key: "guardian",
          label: m.evs_check(),
          loading: guardians.isLoading,
          missing: () => (current.length ? undefined : m.evs_no_guardian()),
          fields: (errors, changed) => (
            <>
              <p className="text-sm">{m.evs_call()}</p>
              {selected && (
                <ListState query={guardians} explain={errorMessage}>
                  {(rows) =>
                    rows.length ? (
                      <Field label={m.evs_guardian()} error={errors.guardianId}>
                        <Select
                          key={student}
                          required
                          name="guardianId"
                          options={rows.map((p) => ({ value: p.id, label: p.name }))}
                          onValueChange={changed}
                        />
                      </Field>
                    ) : (
                      <p role="alert">{m.evs_no_guardian()}</p>
                    )
                  }
                </ListState>
              )}
              <Field label={m.evs_slip()} error={errors.slip}>
                <Input key={student} name="slip" required maxLength={100} />
              </Field>
              <Attest
                key={student}
                text={m.evs_authorised()}
                error={errors.confirm}
                change={changed}
              />
            </>
          ),
        },
      ]}
      review={(form) => [
        { label: m.evs_pupil(), value: selected?.studentName },
        { label: m.evs_guardian(), value: nameOf(current, formText(form, "guardianId")) },
        { label: m.evs_slip(), value: formText(form, "slip") },
      ]}
    />
  );
}
