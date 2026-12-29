import type { Student } from "@cendekia/api-client/people";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { DetailHeader, FactGrid } from "@cendekia/ui/components/detail-header";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page } from "@cendekia/ui/components/page";
import { Tag } from "@cendekia/ui/components/tag";
import { Trail, type TrailEntry } from "@cendekia/ui/components/timeline-trail";
import {
  ArrowCounterClockwiseIcon,
  ArrowLeftIcon,
  CaretDownIcon,
  EyeIcon,
  EyeSlashIcon,
  IdentificationCardIcon,
  PencilSimpleIcon,
} from "@phosphor-icons/react";
import { useMutation, useQuery, type UseQueryResult } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { ListState } from "~/components/directory/directory-card";
import { CustomFieldsCard } from "~/components/forms/custom-fields-card";

import { read } from "../hooks/student-api";
import { classHistory, revealNik, statusHistory } from "../hooks/student-status-api";
import type { GuardianAccess } from "../model/guardian";
import type { Access } from "../model/student-form";
import {
  departure,
  eventLabel,
  placementEnd,
  reasonLabel,
  statusLabel,
  studentProblem,
  type ChangeKind,
} from "../model/student-status";
import { GuardianDetail } from "./guardian-detail";
import { StudentAccountCard } from "./student-account-card";
import { StudentBiodata } from "./student-biodata";
import { StudentEditor } from "./student-editor";
import { StudentGuardians } from "./student-guardians";
import { changeTitle, StudentStatusDialog } from "./student-status-dialog";
import { focus, RecordWaiting } from "./waiting";

type Props = {
  unit: string;
  id: string;
  can: Access;
  guardians: GuardianAccess;
  /** What another module knows about the student, shown below their guardians. */
  more?: (student: string) => ReactNode;
  back: () => void;
};

type ClassRows = Awaited<ReturnType<typeof classHistory>>;
type StatusRows = Awaited<ReturnType<typeof statusHistory>>;

/** One student: identity, guardians, class history and status history. Opening it is an audited read. */
export function StudentDetail({ unit, id, can, guardians, more, back }: Props) {
  const [guardian, viewGuardian] = useState<string>();
  const [lastGuardian, setLastGuardian] = useState<string>();
  const [open, setOpen] = useState<ChangeKind | "edit">();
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
  function close(saved: boolean) {
    setOpen(undefined);
    if (!saved) return;
    toast.success(m.pupil_saved());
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
    <Page className="wrap-anywhere">
      <Block data-slot="page-header" className="flex flex-col items-start gap-3">
        <Button ref={lastGuardian ? undefined : focus} variant="ghost" onClick={back}>
          <ArrowLeftIcon aria-hidden />
          {m.student_back()}
        </Button>
        {student && <StudentHeader student={student} can={can} open={setOpen} />}
      </Block>
      {student && student.status !== "active" && (
        <Notice tone="warning" title={m.student_view_only()}>
          {departure(student, history.data)}
        </Notice>
      )}
      {student ? (
        <Block className="grid items-start gap-3 @4xl:grid-cols-3">
          <div className="flex min-w-0 flex-col gap-3 @4xl:col-span-2">
            <Card>
              <CardHeader icon={<IdentificationCardIcon />} title={m.pupil_section_identity()} />
              <CardBody>
                <Identity key={student.id} unit={unit} student={student} reveal={can.reveal} />
              </CardBody>
            </Card>
            {can.biodata && <StudentBiodata unit={unit} student={student} can={can.biodata} />}
            <CustomFieldsCard
              unit={unit}
              entity="student"
              id={student.id}
              canEdit={can.edit && student.status === "active"}
            />
            {guardians.read && (
              <StudentGuardians
                unit={unit}
                student={student}
                can={guardians}
                last={lastGuardian}
                open={viewGuardian}
              />
            )}
            {can.account && <StudentAccountCard unit={unit} student={student} can={can.account} />}
            {more?.(student.id)}
          </div>
          <div className="flex min-w-0 flex-col gap-3">
            {can.classes && (
              <History
                title={m.student_classes()}
                query={classes}
                empty={m.student_no_class()}
                entry={classEntry}
              />
            )}
            <History
              title={m.student_statuses()}
              query={history}
              empty={m.student_no_status()}
              entry={statusEntry}
            />
          </div>
        </Block>
      ) : (
        <RecordWaiting query={detail} explain={studentProblem} />
      )}
      {student && open && (
        <StudentChange unit={unit} student={student} can={can} kind={open} close={close} />
      )}
    </Page>
  );
}

function StudentChange({
  unit,
  student,
  can,
  kind,
  close,
}: {
  unit: string;
  student: Student;
  can: Access;
  kind: ChangeKind | "edit";
  close: (saved: boolean) => void;
}) {
  return kind === "edit" ? (
    <StudentEditor unit={unit} can={can} id={student.id} close={close} />
  ) : (
    <StudentStatusDialog unit={unit} student={student} kind={kind} close={close} />
  );
}

function StudentHeader({
  student,
  can,
  open,
}: {
  student: Student;
  can: Access;
  open: (action: ChangeKind | "edit") => void;
}) {
  return (
    <DetailHeader
      className="w-full"
      visual={<Avatar name={student.fullName} size="xl" aria-hidden />}
      title={student.fullName}
      status={
        <Badge tone={student.status === "active" ? "success" : "neutral"}>
          {statusLabel[student.status]()}
        </Badge>
      }
      facts={student.nis && <Tag>{`${m.pupil_nis()} ${student.nis}`}</Tag>}
      actions={<Actions student={student} can={can} open={open} />}
    />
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
  if (student.status !== "active")
    return (
      can.reinstate && (
        <Button onClick={() => open("reinstate")}>
          <ArrowCounterClockwiseIcon aria-hidden />
          {changeTitle.reinstate()}
        </Button>
      )
    );
  const changes = (["transfer", "graduate", "withdraw"] as const).filter((kind) => can[kind]);
  return (
    <>
      {changes.length > 0 && (
        <Menu>
          <MenuTrigger asChild>
            <Button>
              {m.student_change_status()}
              <CaretDownIcon aria-hidden />
            </Button>
          </MenuTrigger>
          <MenuContent align="end">
            {changes.map((kind) => (
              <MenuItem key={kind} onSelect={() => open(kind)}>
                {changeTitle[kind]()}
              </MenuItem>
            ))}
          </MenuContent>
        </Menu>
      )}
      {can.edit && (
        <Button
          variant="primary"

          onClick={() => open("edit")}
        >
          <PencilSimpleIcon aria-hidden />
          {m.pupil_edit_action()}
        </Button>
      )}
    </>
  );
}

function Identity({ unit, student, reveal }: { unit: string; student: Student; reveal: boolean }) {
  return (
    <FactGrid
      items={[
        { label: m.pupil_nis(), value: student.nis || "-" },
        { label: m.pupil_nisn(), value: student.nisn || "-" },
        {
          label: m.staff_gender(),
          value: student.gender === "male" ? m.staff_male() : m.staff_female(),
        },
        { label: m.pupil_birthday(), value: formatDate(student.birthDate) },
        { label: m.pupil_birthplace(), value: student.birthPlace || "-" },
        { label: m.pupil_origin(), value: student.originSchoolName || "-" },
        {
          label: m.pupil_address(),
          value: <span className="whitespace-pre-line">{student.address || "-"}</span>,
        },
        {
          label: m.staff_nik(),
          value: student.nikMasked ? (
            <Nik unit={unit} id={student.id} masked={student.nikMasked} reveal={reveal} />
          ) : (
            "-"
          ),
        },
      ]}
    />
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
    <span className="flex flex-col items-end gap-1">
      <span className="flex flex-wrap items-center justify-end gap-2">
        <span className="tabular">{full.data ?? masked}</span>
        {reveal && (
          <Button
            size="sm"

            loading={full.isPending}
            aria-describedby="nik-logged"
            onClick={() => (full.data ? full.reset() : full.mutate())}
          >
            {full.data ? <EyeSlashIcon aria-hidden /> : <EyeIcon aria-hidden />}
            {full.data ? m.student_hide() : m.student_show()}
          </Button>
        )}
      </span>
      {reveal && (
        <span id="nik-logged" className="text-xs font-normal text-muted-foreground">
          {m.student_nik_logged()}
        </span>
      )}
      {full.error && (
        <span role="alert" className="text-sm font-normal text-destructive-ink">
          {studentProblem(full.error)}
        </span>
      )}
    </span>
  );
}

const classEntry = (row: ClassRows[number]): TrailEntry => ({
  key: row.enrolmentId + row.effectiveFrom + row.classGroupId,
  who: row.classGroupName,
  what: m.enrol_option({ year: row.schoolYearName, number: row.semesterNumber }),
  when: "",
  tone: row.effectiveTo ? "default" : "success",
  note: [
    row.effectiveTo
      ? m.student_range({ from: formatDate(row.effectiveFrom), to: formatDate(row.effectiveTo) })
      : m.student_from({ from: formatDate(row.effectiveFrom) }),
    row.endReason && placementEnd[row.endReason](),
  ]
    .filter(Boolean)
    .join(". "),
});

const statusEntry = (row: StatusRows[number]): TrailEntry => ({
  key: row.id,
  who: eventLabel[row.event](),
  what: row.destinationSchoolName ?? "",
  when: formatDate(row.effectiveOn),
  note:
    [row.withdrawalReason && reasonLabel[row.withdrawalReason](), row.note]
      .filter(Boolean)
      .join(". ") || undefined,
});

function History<T>({
  title,
  query,
  empty,
  entry,
}: {
  title: string;
  query: UseQueryResult<readonly T[]>;
  empty: string;
  entry: (row: T) => TrailEntry;
}) {
  return (
    <Card>
      <CardHeader title={title} />
      <ListState
        query={query}
        explain={studentProblem}
        empty={
          query.data?.length === 0 ? (
            <p className="px-5 pb-5 text-sm text-muted-foreground">{empty}</p>
          ) : undefined
        }
      >
        {(rows) => (
          <CardBody>
            <Trail entries={rows.map(entry)} />
          </CardBody>
        )}
      </ListState>
    </Card>
  );
}
