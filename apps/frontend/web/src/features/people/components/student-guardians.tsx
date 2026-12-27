import type { Student } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { PlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { ListState } from "~/components/directory/directory-card";

import { studentGuardians } from "../hooks/guardian-api";
import { guardianProblem, type GuardianAccess } from "../model/guardian";
import { GuardianAddDialog } from "./guardian-add-dialog";
import type { Outcome } from "./guardian-form";
import { GuardianLinks } from "./guardian-links";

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
  const active = student.status === "active";
  const rows = useQuery({
    queryKey: ["student-guardians", unit, student.id, ended],
    queryFn: () => studentGuardians(unit, student.id, ended),
    gcTime: 0,
  });
  const primary = rows.data?.find((row) => row.isPrimary)?.guardianName;
  function close(outcome: Outcome) {
    add(false);
    if (outcome === "saved") toast.success(m.family_saved());
    if (outcome) void rows.refetch();
  }
  return (
    <Card>
      <CardHeader
        title={m.family_title()}
        actions={
          active &&
          can.add &&
          rows.data && (
            <Button onClick={() => add(true)}>
              <PlusIcon aria-hidden />
              {m.family_add()}
            </Button>
          )
        }
      />
      <ListState
        query={rows}
        explain={guardianProblem}
        empty={
          rows.data?.length === 0 ? (
            <p className="px-5 pb-5 text-sm text-muted-foreground">{m.family_none()}</p>
          ) : undefined
        }
      >
        {(links) => (
          <GuardianLinks
            unit={unit}
            links={links}
            label={(row) => row.guardianName ?? "-"}
            can={{ change: active && can.change, end: can.end }}
            replaces={primary && m.family_replaces({ name: primary })}
            focused={last}
            open={(row) => open(row.guardianId)}
            done={close}
          />
        )}
      </ListState>
      <CardFooter>
        <label className="flex min-h-6 items-center gap-2">
          <Checkbox checked={ended} onCheckedChange={(value) => setEnded(value === true)} />
          {m.family_history()}
        </label>
      </CardFooter>
      {adding && (
        <GuardianAddDialog unit={unit} student={student} primary={primary} close={close} />
      )}
    </Card>
  );
}
