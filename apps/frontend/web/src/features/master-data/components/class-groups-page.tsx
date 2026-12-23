import { getListClassGroupsQueryKey, type ClassGroup } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";

import { classGroupsApi, type GroupWrite } from "../hooks/class-groups-api";
import { groupProblem } from "../model/group-problem";
import { control, GroupEditor, row, type GroupEditorProps } from "./group-editor";

type Permissions = { create: boolean; assign: boolean; staff: boolean };

export function ClassGroupsPage({ unit, can }: { unit: string | null; can: Permissions }) {
  return (
    <Page>
      <PageHeader title={m.nav_class_groups()} />
      <Block className="flex flex-col gap-4">
        {unit ? <Groups unit={unit} can={can} /> : <PageMessage>{m.group_choose()}</PageMessage>}
      </Block>
    </Page>
  );
}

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
  const [selection, setSelection] = useState("");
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
    loading: options.isPending,
    error: options.error ?? groups.error,
    grades: grades.filter((g) => !g.archived),
    teachers: staff.filter((person) => person.positions.length),
    teacher: (id?: string, name?: string) =>
      id
        ? (name ?? staff.find((s) => s.id === id)?.fullName ?? m.group_unknown())
        : m.group_cleared(),
  };
}

function Groups({ unit, can }: { unit: string; can: Permissions }) {
  const client = useQueryClient();
  const { years, year, groups, grades, teachers, teacher, ...structure } = useStructure(
    unit,
    can.staff,
  );
  const { editor, open, form } = useEditor(unit);
  if (structure.error)
    return (
      <>
        <p role="alert">{groupProblem(structure.error)}</p>
        <Button onClick={() => void client.invalidateQueries({ queryKey: ["structure", unit] })}>
          {m.period_retry()}
        </Button>
      </>
    );
  if (structure.loading) return <p>{m.group_loading()}</p>;
  if (!year) return <p>{m.period_empty()}</p>;
  const editable = year.status !== "closed" && can.staff;
  return (
    <>
      <div className={row}>
        <label>
          {m.group_year()}
          <select
            className={control}
            value={year.id}
            onChange={(e) => structure.setSelection(e.target.value)}
          >
            {years.map((y) => (
              <option key={y.id} value={y.id}>
                {y.name}
              </option>
            ))}
          </select>
        </label>
        {editable && can.create && (
          <AddGroup ready={!!grades.length && !!teachers.length} onAdd={() => open("new")} />
        )}
      </div>
      <GroupList groups={groups.data} teacher={teacher} onOpen={open} />
      {editor && (
        <GroupEditor
          {...form}
          unit={unit}
          year={year}
          grades={grades}
          teachers={teachers}
          teacher={teacher}
          canAssign={editable && can.assign && teachers.length > 0}
          onClose={() => open()}
        />
      )}
    </>
  );
}

function AddGroup({ ready, onAdd }: { ready: boolean; onAdd: () => void }) {
  return ready ? <Button onClick={onAdd}>{m.group_add()}</Button> : <p>{m.group_start()}</p>;
}

type ListProps = {
  groups: ClassGroup[] | undefined;
  teacher: GroupEditorProps["teacher"];
  onOpen: (group: ClassGroup) => void;
};

function GroupList({ groups, teacher, onOpen }: ListProps) {
  if (!groups) return <p>{m.group_loading()}</p>;
  if (groups.length === 0) return <p>{m.group_empty()}</p>;
  return (
    <Card className="gap-0 divide-y py-0">
      {groups.map((g) => (
        <div key={g.id} className={row + " p-4"}>
          <div className="min-w-0 wrap-anywhere">
            <h2 className="font-semibold">{g.name}</h2>
            <p className="text-muted-foreground">
              {teacher(g.homeroomStaffId, g.homeroomStaffName)}
            </p>
          </div>
          <Button variant="secondary" onClick={() => onOpen(g)}>
            {m.group_history({ name: g.name })}
          </Button>
        </div>
      ))}
    </Card>
  );
}
