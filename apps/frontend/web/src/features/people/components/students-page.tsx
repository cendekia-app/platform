import type { StudentStatus, StudentSummary } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { DataList, NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon } from "@phosphor-icons/react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { ExportList } from "~/components/data-transfer/export-list";
import { DirectoryCard } from "~/components/directory/directory-card";
import { usePrivateList } from "~/components/directory/use-private-list";
import { PageMessage } from "~/components/states/page-message";

import { students } from "../hooks/student-api";
import type { GuardianAccess } from "../model/guardian";
import type { Access } from "../model/student-form";
import { statusLabel, studentProblem } from "../model/student-status";
import { StudentDetail } from "./student-detail";
import { StudentEditor } from "./student-editor";

type Props = {
  can: Access;
  guardians: GuardianAccess;
  more?: (student: string) => ReactNode;
  /** The student to show on arrival, from the search box. */
  opened?: string;
  /** Where somebody who may not list the pupils came from, such as a homeroom teacher from the class list. */
  onLeave: () => void;
};
export function StudentsPage({ unit, onLeave, ...access }: Props & { unit: string | null }) {
  if (unit && access.can.list) return <Directory key={unit} unit={unit} {...access} />;
  if (unit && access.can.read && access.opened)
    return <StudentDetail {...access} unit={unit} id={access.opened} back={onLeave} />;
  return (
    <Page>
      <PageHeader title={m.nav_students()} />
      <Block>
        <PageMessage>{unit ? m.pupil_denied() : m.pupil_choose()}</PageMessage>
      </Block>
    </Page>
  );
}

const columns: DataColumn[] = [
  { label: m.staff_name(), main: true },
  { label: m.pupil_nis(), width: "w-28", strong: true },
  { label: m.staff_gender(), width: "w-32" },
];

const statuses = Object.entries(statusLabel).map(([value, label]) => ({ value, label: label() }));

function Directory({
  unit,
  can,
  guardians,
  more,
  opened,
}: Omit<Props, "onLeave"> & { unit: string }) {
  const list = usePrivateList();
  const [status, setStatus] = useState<StudentStatus>("active");
  const [viewing, view] = useState(can.read ? opened : undefined);
  const [last, setLast] = useState<string>();
  const [adding, add] = useState(false);
  const query = useQuery({
    queryKey: ["student-page", unit, list.token],
    queryFn: () => students(unit, list.term, status, list.cursor),
    enabled: !viewing,
    placeholderData: keepPreviousData,
    gcTime: 0,
  });
  if (viewing)
    return (
      <StudentDetail
        unit={unit}
        id={viewing}
        can={can}
        guardians={guardians}
        more={more}
        back={() => {
          setLast(viewing);
          view(undefined);
          void query.refetch();
        }}
      />
    );
  const create = can.create && (
    <Button variant="primary" onClick={() => add(true)}>
      <PlusIcon aria-hidden />
      {m.pupil_new()}
    </Button>
  );
  const filtered = !!list.term || status !== "active";
  return (
    <Page>
      <PageHeader
        title={m.nav_students()}
        actions={create && <span className="contents max-sm:hidden">{create}</span>}
      />
      <Block>
        <DirectoryCard
          list={list}
          query={query}
          placeholder={m.enrol_search()}
          explain={studentProblem}
          filters={
            <>
              <Select
                aria-label={m.student_status()}
                className="w-44"
                options={statuses}
                value={status}
                onValueChange={(value) => {
                  setStatus(value as StudentStatus);
                  list.restart();
                }}
              />
              <ExportList source="people.students" filters={{ q: list.term, status }} />
            </>
          }
          empty={{ title: filtered ? m.pupil_no_results() : m.pupil_empty() }}
        >
          {(items) => (
            <DataList
              columns={columns}
              rows={items.map((row) => ({
                key: row.id,
                cells: cells(row),
                focused: row.id === last,
                onClick: can.read ? () => view(row.id) : undefined,
              }))}
            />
          )}
        </DirectoryCard>
      </Block>
      {create && <ActionDock>{create}</ActionDock>}
      {adding && (
        <StudentEditor
          unit={unit}
          can={can}
          close={(saved) => {
            add(false);
            if (!saved) return;
            toast.success(m.pupil_saved());
            void query.refetch();
          }}
        />
      )}
    </Page>
  );
}

const cells = (row: StudentSummary) => [
  <NameCell key="name" name={row.fullName} />,
  row.nis ?? "-",
  row.gender === "male" ? m.staff_male() : m.staff_female(),
];
