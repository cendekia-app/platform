import type { RolloverClass, RolloverStudent, YearRollover } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { DataList, NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { rolloverApi } from "../hooks/rollover-api";
import { classResult, decisionText } from "../model/plan";
import { DecisionForm } from "./decision-form";

const columns: DataColumn[] = [
  { label: m.staff_name(), main: true },
  { label: m.pupil_nis(), width: "w-24", hide: "@lg" },
  { label: m.roll_decision(), width: "w-24", strong: true },
];

/** The pupils of one class with what was decided for each. Deciding replaces the list, then returns to it. */
export function ClassSheet({
  unit,
  plan,
  row,
  editable,
  onSaved,
  onClose,
}: {
  unit: string;
  plan: YearRollover;
  row: RolloverClass;
  editable: boolean;
  onSaved: (plan: YearRollover) => void;
  onClose: () => void;
}) {
  const [picked, pick] = useState<Set<string>>(new Set());
  const [deciding, decide] = useState<RolloverStudent[]>();
  const students = useQuery({
    queryKey: ["rollover", unit, "students", plan.id, row.classGroupId ?? "none"],
    queryFn: () => rolloverApi.students(unit, plan.id, row.classGroupId),
    gcTime: 0,
  });
  if (deciding)
    return (
      <DecisionForm
        unit={unit}
        plan={plan}
        row={row}
        students={deciding}
        whole={picked.size === 0 && !!row.classGroupId}
        onSaved={(next) => {
          toast.success(m.roll_decided({ n: deciding.length }));
          pick(new Set());
          decide(undefined);
          onSaved(next);
        }}
        onClose={() => decide(undefined)}
      />
    );
  const rows = students.data ?? [];
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{row.name || m.roll_no_class()}</SheetTitle>
          <SheetDescription>
            {row.undecided === row.pupils
              ? m.roll_count_pupils({ n: row.pupils })
              : classResult(row)}
          </SheetDescription>
        </SheetHeader>
        <SheetBody className="p-0">
          <div className="px-2 py-6 sm:px-3">
            <ListState query={students} explain={errorMessage}>
              {(items) => (
                <DataList
                  columns={columns}
                  empty={m.roll_empty()}
                  {...(editable ? { selected: picked, onSelect: pick } : {})}
                  rows={items.map((student) => ({
                    key: student.studentId,
                    cells: [
                      <NameCell key="name" size="sm" name={student.studentName} />,
                      student.studentNis ?? "-",
                      decisionText(student) ?? (
                        <Badge key="none" tone="warning">
                          {m.roll_undecided_short()}
                        </Badge>
                      ),
                    ],
                    ...(editable
                      ? {
                          onClick: () => {
                            pick(new Set([student.studentId]));
                            decide([student]);
                          },
                        }
                      : {}),
                  }))}
                />
              )}
            </ListState>
          </div>
        </SheetBody>
        {editable && rows.length > 0 && (
          <SheetFooter>
            <Button
              variant="primary"
              className="sm:ml-auto"
              onClick={() =>
                decide(
                  picked.size ? rows.filter(({ studentId }) => picked.has(studentId)) : [...rows],
                )
              }
            >
              {picked.size ? m.roll_decide_picked({ n: picked.size }) : m.roll_decide_all()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
