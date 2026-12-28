import type { Halaqah } from "@cendekia/api-client/tahfizh";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { readClasses, readClassMembers } from "~/api/class-members";
import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { CheckList } from "~/components/forms/check-list";

import { keys } from "../hooks/tahfizh-api";
import { circleOf, pickWithin } from "../model/membership";

/** Picks pupils class by class; the choice from an earlier class stays when another one is opened. */
export function ClassPicker({
  unit,
  today,
  others,
  value,
  onChange,
}: {
  unit: string;
  today: string;
  others: readonly Halaqah[];
  value: readonly string[];
  onChange: (value: string[]) => void;
}) {
  const [asked, ask] = useState<string>();
  const classes = useQuery({
    queryKey: keys.classes(unit),
    queryFn: () => readClasses(unit, today),
  });
  const semester = classes.data?.semesterId ?? "";
  const group = asked ?? classes.data?.items[0]?.id ?? "";
  const members = useQuery({
    queryKey: keys.members(unit, group),
    queryFn: () => readClassMembers(unit, semester, group),
    enabled: group !== "",
    gcTime: 0,
  });
  return (
    <ListState query={classes} explain={errorMessage}>
      {({ items }) =>
        items.length === 0 ? (
          <p className="text-sm text-muted-foreground">{m.gate_no_class_hint()}</p>
        ) : (
          <>
            <Field label={m.hlq_from_class()} hint={m.hlq_move_hint()}>
              <Select
                value={group}
                onValueChange={ask}
                options={items.map(({ id, name }) => ({ value: id, label: name }))}
              />
            </Field>
            <ListState
              query={members}
              explain={errorMessage}
              empty={
                members.data?.length === 0 ? (
                  <p className="text-sm text-muted-foreground">{m.gate_nobody()}</p>
                ) : undefined
              }
            >
              {(rows) => (
                <CheckList
                  label={m.thf_pupil()}
                  options={rows.map(({ studentId, studentName }) => {
                    const circle = circleOf(others, studentId);
                    return {
                      value: studentId,
                      label: circle
                        ? m.hlq_in_other({ name: studentName, circle: circle.name })
                        : studentName,
                    };
                  })}
                  value={value}
                  onChange={(next) =>
                    onChange(
                      pickWithin(
                        value,
                        rows.map(({ studentId }) => studentId),
                        next,
                      ),
                    )
                  }
                />
              )}
            </ListState>
          </>
        )
      }
    </ListState>
  );
}
