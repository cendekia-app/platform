import { getListClassGroupsQueryKey, type ClassGroup } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PlusIcon } from "@phosphor-icons/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useRef, useState } from "react";

import { ExportList } from "~/components/data-transfer/export-list";
import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";

import { classGroupsApi, type GroupWrite } from "../hooks/class-groups-api";
import { groupProblem } from "../model/group-problem";
import { GroupEditor, type GroupEditorProps } from "./group-editor";

type Permissions = { create: boolean; assign: boolean; staff: boolean };

/** The open editor and its save, which keeps one idempotency key per unchanged form. */
function useEditor(unit: string) {
  const client = useQueryClient();
  const [editor, setEditor] = useState<"new" | ClassGroup>();
  const key = useRef("");
  const save = useMutation({
    mutationFn: (change: GroupWrite) => classGroupsApi.write(unit, change),
    onSuccess: async (_, change) => {
      await Promise.all([
        client.invalidateQueries({ queryKey: ["structure", unit] }),
        client.invalidateQueries({ queryKey: getListClassGroupsQueryKey() }),
      ]);
      key.current = crypto.randomUUID();
      if (change.kind === "create") setEditor(undefined);
    },
  });
  function renew() {
    if (save.isPending) return false;
    key.current = crypto.randomUUID();
    save.reset();
    return true;
  }
  return {
    editor,
    open: (next?: "new" | ClassGroup) => {
      if (renew()) setEditor(next);
    },
    form: {
      group: editor === "new" ? undefined : editor,
      pending: save.isPending,
      error: save.error,
      onEdit: () => void renew(),
      onSave: (change) => save.mutate({ ...change, key: key.current }),
    } satisfies Partial<GroupEditorProps>,
  };
}

function useStructure(unit: string, withStaff: boolean) {
  // Kenaikan Kelas links here with the next year already chosen.
  const [selection, setSelection] = useQueryState("tahun", parseAsString);
  const options = useQuery({
    queryKey: ["structure", unit, "options", withStaff],
    queryFn: () => classGroupsApi.options(unit, withStaff),
  });
  const { years = [], grades = [], staff = [] } = options.data ?? {};
  const year =
    years.find((y) => y.id === selection) ?? years.find((y) => y.status === "active") ?? years[0];
  const groups = useQuery({
    queryKey: ["structure", unit, "groups", year?.id],
    queryFn: () => classGroupsApi.groups(unit, year?.id ?? ""),
    enabled: !!year,
  });
  return {
    years,
    year,
    groups,
    setSelection,
    options,
    grades,
    teachers: staff.filter((person) => person.positions.length),
    teacher: (id?: string, name?: string) =>
      id
        ? (name ?? staff.find((s) => s.id === id)?.fullName ?? m.group_unknown())
        : m.group_cleared(),
  };
}

const columns: DataColumn[] = [
  { label: m.group_name(), main: true },
  { label: m.group_grade(), width: "w-32" },
  { label: m.group_teacher(), width: "w-56", strong: true },
  { label: m.group_students(), width: "w-24", align: "right" },
];

export function ClassGroupsPage({ unit, can }: { unit: string | null; can: Permissions }) {
  if (unit) return <Groups key={unit} unit={unit} can={can} />;
  return (
    <Page>
      <PageHeader title={m.nav_class_groups()} />
      <Block>
        <PageMessage>{m.group_choose()}</PageMessage>
      </Block>
    </Page>
  );
}

const isOpen = (year: { status: string } | undefined) => !!year && year.status !== "closed";

/** Says what a school still needs before its first class, to those who can add one. */
function NoGroups({ start }: { start: boolean }) {
  return <EmptyState title={m.group_empty()} description={start ? m.group_start() : undefined} />;
}

function Groups({ unit, can }: { unit: string; can: Permissions }) {
  const { options, years, year, groups, grades, teachers, teacher, setSelection } = useStructure(
    unit,
    can.staff,
  );
  const { editor, open, form } = useEditor(unit);
  const editable = isOpen(year) && can.staff;
  const openGrades = grades.filter((grade) => !grade.archived);
  const ready = openGrades.length > 0 && teachers.length > 0;
  const add = editable && can.create && ready && (
    <Button variant="primary" onClick={() => open("new")}>
      <PlusIcon aria-hidden />
      {m.group_add()}
    </Button>
  );
  const gradeName = new Map(grades.map((grade) => [grade.id, grade.name]));
  return (
    <Page>
      <PageHeader
        title={m.nav_class_groups()}
        actions={add && <span className="contents max-sm:hidden">{add}</span>}
      />
      <Block>
        <Card>
          {year && (
            <Toolbar
              inset
              className="border-b"
              filters={
                <>
                  <Select
                    aria-label={m.group_year()}
                    className="w-44"
                    value={year.id}
                    onValueChange={(id) => void setSelection(id)}
                    options={years.map((row) => ({ value: row.id, label: row.name }))}
                  />
                  <ExportList source="roster.class_groups" filters={{ schoolYearId: year.id }} />
                </>
              }
            />
          )}
          <ListState
            query={options}
            explain={groupProblem}
            empty={options.data && !year ? <EmptyState title={m.period_empty()} /> : undefined}
          >
            {() => (
              <ListState
                query={groups}
                explain={groupProblem}
                empty={
                  groups.data?.length === 0 ? <NoGroups start={editable && !ready} /> : undefined
                }
              >
                {(rows) => (
                  <DataList
                    columns={columns}
                    rows={rows.map((row) => ({
                      key: row.id,
                      cells: [
                        <span key="name" className="flex min-w-0 items-center gap-2">
                          <span className="truncate">{row.name}</span>
                          {row.archived && <Badge>{m.period_archived()}</Badge>}
                        </span>,
                        gradeName.get(row.gradeLevelId) ?? "-",
                        <span key="teacher" className="truncate">
                          {teacher(row.homeroomStaffId, row.homeroomStaffName)}
                        </span>,
                        String(row.enrolledCount),
                      ],
                      onClick: () => open(row),
                    }))}
                  />
                )}
              </ListState>
            )}
          </ListState>
        </Card>
      </Block>
      {add && <ActionDock>{add}</ActionDock>}
      {editor && year && (
        <GroupEditor
          {...form}
          unit={unit}
          year={year}
          grades={openGrades}
          teachers={teachers}
          teacher={teacher}
          canAssign={editable && can.assign && teachers.length > 0}
          onClose={() => open()}
        />
      )}
    </Page>
  );
}
