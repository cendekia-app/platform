import type { Enrolment } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { readClasses, readClassMembers } from "~/api/class-members";
import { errorMessage } from "~/api/errors";
import { CheckList } from "~/components/forms/check-list";
import { pickWithin } from "~/lib/pick-within";

import { ListState } from "./directory-card";

const fullName = ({ studentName }: Enrolment) => studentName;

/** Picks pupils class by class; the choice from an earlier class stays when another one is opened. */
export function ClassPupils({
  unit,
  today,
  hint,
  nameOf = fullName,
  value,
  onChange,
}: {
  unit: string;
  today: string;
  hint?: string;
  /** What a pupil's tile says, when the name alone is not enough. */
  nameOf?: (pupil: Enrolment) => string;
  value: readonly string[];
  /** `shown` are the pupils of the open class. */
  onChange: (value: string[], shown: readonly Enrolment[]) => void;
}) {
  const [asked, ask] = useState<string>();
  const classes = useQuery({
    queryKey: ["class-pupils", unit, "classes"],
    queryFn: () => readClasses(unit, today),
  });
  const semester = classes.data?.semesterId ?? "";
  const group = asked ?? classes.data?.items[0]?.id ?? "";
  const members = useQuery({
    queryKey: ["class-pupils", unit, "members", group],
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
            <Field label={m.hlq_from_class()} hint={hint}>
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
                  options={rows.map((pupil) => ({
                    value: pupil.studentId,
                    label: nameOf(pupil),
                  }))}
                  value={value}
                  onChange={(next) =>
                    onChange(
                      pickWithin(
                        value,
                        rows.map(({ studentId }) => studentId),
                        next,
                      ),
                      rows,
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
