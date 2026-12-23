import type { Student } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { useMutation, useQuery, type UseQueryResult } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import { read } from "../hooks/student-api";
import { classHistory, revealNik, statusHistory } from "../hooks/student-status-api";
import type { GuardianAccess } from "../model/guardian";
import type { Access } from "../model/student-form";
import {
  day,
  departure,
  eventLabel,
  placementEnd,
  reasonLabel,
  statusLabel,
  studentProblem,
  type ChangeKind,
} from "../model/student-status";
import { GuardianDetail } from "./guardian-detail";
import { StudentEditor } from "./student-editor";
import { StudentGuardians } from "./student-guardians";
import { changeTitle, StudentStatusDialog } from "./student-status-dialog";
import { focus, Waiting } from "./waiting";

type Props = {
  unit: string;
  id: string;
  can: Access;
  guardians: GuardianAccess;
  back: () => void;
};

/** One student: identity, class history and status history. Opening it is an audited read. */
export function StudentDetail({ unit, id, can, guardians, back }: Props) {
  const [guardian, viewGuardian] = useState<string>();
  const [lastGuardian, setLastGuardian] = useState<string>();
  const [open, setOpen] = useState<ChangeKind | "edit">();
  const [saved, setSaved] = useState(false);
  const detail = useQuery({
    queryKey: ["student-detail", unit, id],
    queryFn: () => read(unit, id),
    gcTime: 0,
    staleTime: Infinity,
  });
  const history = useQuery({
    queryKey: ["student-status-history", unit, id],
    queryFn: () => statusHistory(unit, id),
    gcTime: 0,
  });
  const classes = useQuery({
    queryKey: ["student-class-history", unit, id],
    queryFn: () => classHistory(unit, id),
    enabled: can.classes,
    gcTime: 0,
  });
  const student = detail.data;
  function close(success: boolean) {
    setOpen(undefined);
    setSaved(success);
    if (!success) return;
    void detail.refetch();
    void history.refetch();
    if (can.classes) void classes.refetch();
  }
  if (guardian)
    return (
      <GuardianDetail
        unit={unit}
        id={guardian}
        can={guardians}
        back={() => {
          setLastGuardian(guardian);
          viewGuardian(undefined);
        }}
      />
    );
  return (
    <>
      <Button
        ref={lastGuardian ? undefined : focus}
        variant="secondary"
        className="justify-self-start"
        onClick={back}
      >
        {m.student_back()}
      </Button>
      {saved && <output>{m.pupil_saved()}</output>}
      {student ? (
        <>
          <Card>
            <CardBody className="grid gap-4">
              <div className="flex flex-wrap items-center gap-2 wrap-anywhere">
                <h2 className="text-lg font-semibold">{student.fullName}</h2>
                <Badge tone={student.status === "active" ? "success" : "neutral"}>
                  {statusLabel[student.status]()}
                </Badge>
              </div>
              {student.status !== "active" && (
                <p>
                  <strong>{m.student_view_only()}</strong> {departure(student, history.data)}
                </p>
              )}
              <Actions student={student} can={can} open={setOpen} />
              <Identity key={student.id} unit={unit} student={student} reveal={can.reveal} />
            </CardBody>
          </Card>
          {guardians.read && (
            <StudentGuardians
              unit={unit}
              student={student}
              can={guardians}
              last={lastGuardian}
              open={viewGuardian}
            />
          )}
          {can.classes && <Classes rows={classes} />}
          <Statuses rows={history} />
          {open === "edit" && <StudentEditor unit={unit} can={can} id={id} close={close} />}
          {open && open !== "edit" && (
            <StudentStatusDialog unit={unit} student={student} kind={open} close={close} />
          )}
        </>
      ) : (
        <Waiting query={detail} />
      )}
    </>
  );
}

function Actions({
  student,
  can,
  open,
}: {
  student: Student;
  can: Access;
  open: (action: ChangeKind | "edit") => void;
}) {
  const active = student.status === "active";
  const changes: ChangeKind[] = active
    ? (["transfer", "graduate", "withdraw"] as const).filter((kind) => can[kind])
    : can.reinstate
      ? ["reinstate"]
      : [];
  const edit = active && can.edit;
  if (!edit && !changes.length) return null;
  return (
    <div className="flex flex-wrap gap-2">
      {edit && <Button onClick={() => open("edit")}>{m.pupil_edit_action()}</Button>}
      {changes.map((kind) => (
        <Button key={kind} variant="secondary" onClick={() => open(kind)}>
          {changeTitle[kind]()}
        </Button>
      ))}
    </div>
  );
}

function Identity({ unit, student, reveal }: { unit: string; student: Student; reveal: boolean }) {
  const facts: [string, ReactNode][] = [
    [m.pupil_nis(), student.nis],
    [m.pupil_nisn(), student.nisn],
    [
      m.staff_nik(),
      student.nikMasked && (
        <Nik unit={unit} id={student.id} masked={student.nikMasked} reveal={reveal} />
      ),
    ],
    [m.staff_gender(), student.gender === "male" ? m.staff_male() : m.staff_female()],
    [m.pupil_birthplace(), student.birthPlace],
    [m.pupil_birthday(), day(student.birthDate)],
    [m.pupil_address(), student.address],
    [m.pupil_origin(), student.originSchoolName],
  ];
  return (
    <dl className="grid gap-x-8 gap-y-3 sm:grid-cols-2">
      {facts.map(([label, value]) => (
        <div key={label} className="min-w-0">
          <dt className="text-sm text-muted-foreground">{label}</dt>
          <dd className="wrap-anywhere whitespace-pre-line">{value || "—"}</dd>
        </div>
      ))}
    </dl>
  );
}

/** The masked NIK. "Tampilkan" asks for the full number, which the server records before answering. */
function Nik({
  unit,
  id,
  masked,
  reveal,
}: {
  unit: string;
  id: string;
  masked: string;
  reveal: boolean;
}) {
  const full = useMutation({ gcTime: 0, mutationFn: () => revealNik(unit, id) });
  return (
    <>
      <span className="tabular-nums">{full.data ?? masked}</span>
      {reveal && (
        <span className="mt-1 flex flex-wrap items-center gap-2">
          <Button
            size="sm"
            variant="secondary"
            disabled={full.isPending}
            aria-describedby="nik-logged"
            onClick={() => (full.data ? full.reset() : full.mutate())}
          >
            {full.data ? m.student_hide() : m.student_show()}
          </Button>
          <span id="nik-logged" className="text-sm text-muted-foreground">
            {m.student_nik_logged()}
          </span>
        </span>
      )}
      {full.error && (
        <span role="alert" className="block text-sm text-destructive-ink">
          {studentProblem(full.error)}
        </span>
      )}
    </>
  );
}

function Classes({ rows }: { rows: UseQueryResult<Awaited<ReturnType<typeof classHistory>>> }) {
  return (
    <History title={m.student_classes()} query={rows} empty={m.student_no_class()}>
      {rows.data?.map((row) => (
        <li key={row.enrolmentId + row.effectiveFrom + row.classGroupId} className="py-3">
          <strong>{row.classGroupName}</strong>
          <p className="text-sm text-muted-foreground">
            {m.enrol_option({ year: row.schoolYearName, number: row.semesterNumber })}
          </p>
          <p className="text-sm">
            {row.effectiveTo
              ? m.student_range({ from: day(row.effectiveFrom), to: day(row.effectiveTo) })
              : m.student_from({ from: day(row.effectiveFrom) })}
            {row.endReason && " · " + placementEnd[row.endReason]()}
          </p>
        </li>
      ))}
    </History>
  );
}

function Statuses({ rows }: { rows: UseQueryResult<Awaited<ReturnType<typeof statusHistory>>> }) {
  return (
    <History title={m.student_statuses()} query={rows} empty="—">
      {rows.data?.map((row) => (
        <li key={row.id} className="py-3 wrap-anywhere">
          <strong>{eventLabel[row.event]()}</strong>
          <p className="text-sm">
            {[
              day(row.effectiveOn),
              row.destinationSchoolName,
              row.withdrawalReason && reasonLabel[row.withdrawalReason](),
            ]
              .filter(Boolean)
              .join(" · ")}
          </p>
          {row.note && <p className="text-sm text-muted-foreground">{row.note}</p>}
        </li>
      ))}
    </History>
  );
}

function History({
  title,
  query,
  empty,
  children,
}: {
  title: string;
  query: UseQueryResult<readonly unknown[]>;
  empty: string;
  children: ReactNode;
}) {
  return (
    <Card>
      <CardBody>
        <h2 className="font-semibold">{title}</h2>
        {!query.data ? (
          <Waiting query={query} />
        ) : query.data.length ? (
          <ol className="divide-y">{children}</ol>
        ) : (
          <p>{empty}</p>
        )}
      </CardBody>
    </Card>
  );
}
