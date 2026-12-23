import type { Student } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { studentGuardians } from "../hooks/guardian-api";
import { guardianProblem, type GuardianAccess } from "../model/guardian";
import { GuardianAddDialog } from "./guardian-add-dialog";
import type { Outcome } from "./guardian-form";
import { GuardianLinks } from "./guardian-links";
import { focus, Waiting } from "./waiting";

type Props = {
  unit: string;
  student: Student;
  can: GuardianAccess;
  /** The guardian just viewed; focus returns to that row. */
  last?: string;
  open: (guardian: string) => void;
};

/** A student's guardians, primary first. A student who left keeps them, and their links can only be ended. */
export function StudentGuardians({ unit, student, can, last, open }: Props) {
  const [ended, setEnded] = useState(false);
  const [adding, add] = useState(false);
  const [saved, setSaved] = useState(false);
  const active = student.status === "active";
  const rows = useQuery({
    queryKey: ["student-guardians", unit, student.id, ended],
    queryFn: () => studentGuardians(unit, student.id, ended),
    gcTime: 0,
  });
  const primary = rows.data?.find((row) => row.isPrimary)?.guardianName;
  function close(outcome: Outcome) {
    add(false);
    setSaved(outcome === "saved");
    if (outcome) void rows.refetch();
  }
  return (
    <Card>
      <CardBody className="grid gap-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 className="font-semibold">{m.family_title()}</h2>
          {active && can.add && rows.data && (
            <Button onClick={() => add(true)}>{m.family_add()}</Button>
          )}
        </div>
        {saved && <output>{m.family_saved()}</output>}
        {!rows.data ? (
          <Waiting query={rows} explain={guardianProblem} />
        ) : rows.data.length ? (
          <GuardianLinks
            unit={unit}
            links={rows.data}
            label={(row) => row.guardianName ?? "—"}
            can={{ change: active && can.change, end: can.end }}
            replaces={primary && m.family_replaces({ name: primary })}
            view={(row) =>
              !row.endedAt && (
                <Button
                  ref={row.guardianId === last ? focus : undefined}
                  aria-label={m.student_open_named({ name: row.guardianName ?? "—" })}
                  onClick={() => open(row.guardianId)}
                >
                  {m.student_open()}
                </Button>
              )
            }
            done={close}
          />
        ) : (
          <p>{m.family_none()}</p>
        )}
        <label className="flex min-h-10 items-center gap-2 text-sm">
          <Checkbox checked={ended} onCheckedChange={(value) => setEnded(value === true)} />
          {m.family_history()}
        </label>
        {adding && (
          <GuardianAddDialog unit={unit} student={student} primary={primary} close={close} />
        )}
      </CardBody>
    </Card>
  );
}
