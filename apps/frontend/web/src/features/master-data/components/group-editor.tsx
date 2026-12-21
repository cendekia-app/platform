import type { ClassGroup } from "@cendekia/api-client/roster";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Input } from "@cendekia/ui/components/input";
import { useQuery } from "@tanstack/react-query";
import type { FormEvent, ReactNode } from "react";

import { classGroupsApi, type GroupWrite } from "../hooks/class-groups-api";
import { groupProblem } from "../model/group-problem";

export const control = "block h-10 w-full min-w-0 rounded-lg bg-card px-3 shadow-control";
export const row = "flex flex-wrap items-center justify-between gap-3";

type Options = Awaited<ReturnType<typeof classGroupsApi.options>>;
type Change = GroupWrite extends infer W ? (W extends unknown ? Omit<W, "key"> : never) : never;

export type GroupEditorProps = {
  unit: string;
  /** Undefined while adding a class group. */
  group: ClassGroup | undefined;
  year: Options["years"][number];
  grades: Options["grades"];
  teachers: Options["staff"];
  teacher: (id?: string, name?: string) => string;
  canAssign: boolean;
  pending: boolean;
  error: unknown;
  onEdit: () => void;
  onClose: () => void;
  onSave: (change: Change) => void;
};

/** Adds a class group, or shows who led one and assigns the next homeroom teacher. */
export function GroupEditor(props: GroupEditorProps) {
  const { unit, group, pending, onClose } = props;
  const history = useQuery({
    queryKey: ["structure", unit, "history", group?.id],
    queryFn: () => classGroupsApi.history(unit, group?.id ?? ""),
    enabled: !!group,
  });
  const form = !group || (props.canAssign && history.isSuccess);
  return (
    <Dialog
      open
      onOpenChange={(visible) => {
        if (!visible) onClose();
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{group ? m.group_history({ name: group.name }) : m.group_add()}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          {group && <History query={history} teacher={props.teacher} />}
          {form && <GroupForm key={history.data?.length} {...props} />}
        </DialogBody>
        <DialogFooter>
          <Button variant="secondary" disabled={pending} onClick={onClose}>
            {m.period_cancel()}
          </Button>
          {form && (
            <Button type="submit" form="group-editor" disabled={pending}>
              {group ? m.group_assign() : m.period_save()}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

type HistoryQuery = {
  data: Awaited<ReturnType<typeof classGroupsApi.history>> | undefined;
  error: unknown;
};

function History({
  query,
  teacher,
}: {
  query: HistoryQuery;
  teacher: GroupEditorProps["teacher"];
}) {
  if (query.error) return <p role="alert">{groupProblem(query.error)}</p>;
  if (!query.data) return <p>{m.group_loading()}</p>;
  if (query.data.length === 0) return <p>{m.group_history_empty()}</p>;
  return (
    <ol className="mb-4 divide-y">
      {query.data.map((h) => (
        <li className={row + " py-2"} key={h.id}>
          <strong>{teacher(h.staffId, h.staffName)}</strong>
          <time dateTime={h.effectiveFrom}>{formatDate(new Date(h.effectiveFrom))}</time>
        </li>
      ))}
    </ol>
  );
}

function GroupForm({
  group,
  year,
  grades,
  teachers,
  pending,
  error,
  onEdit,
  onSave,
}: GroupEditorProps) {
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (pending) return;
    const fields = new FormData(e.currentTarget);
    const field = (name: string) => {
      const value = fields.get(name);
      return typeof value === "string" ? value.trim() : "";
    };
    const staffId = field("staff");
    onSave(
      group
        ? { kind: "assign", id: group.id, body: { staffId, effectiveFrom: field("from") } }
        : {
            kind: "create",
            body: {
              schoolYearId: year.id,
              gradeLevelId: field("grade"),
              name: field("name"),
              homeroomStaffId: staffId,
            },
          },
    );
  }
  return (
    <form id="group-editor" className="grid gap-3" onChange={onEdit} onSubmit={submit}>
      <fieldset className="grid min-w-0 gap-3" disabled={pending}>
        {!group && (
          <>
            <label>
              {m.group_name()}
              <Input name="name" required maxLength={50} pattern=".*\S.*" />
            </label>
            <Choice name="grade" label={m.group_grade()}>
              {grades.map((g) => (
                <option key={g.id} value={g.id}>
                  {g.name}
                </option>
              ))}
            </Choice>
          </>
        )}
        <Choice name="staff" label={m.group_teacher()}>
          {teachers.map((s) => (
            <option key={s.id} value={s.id}>
              {s.fullName}
            </option>
          ))}
        </Choice>
        {group && (
          <label>
            {m.group_from()}
            <Input type="date" name="from" required min={year.startsOn} max={year.endsOn} />
          </label>
        )}
      </fieldset>
      {!!error && <p role="alert">{groupProblem(error)}</p>}
    </form>
  );
}

function Choice({ name, label, children }: { name: string; label: string; children: ReactNode }) {
  return (
    <label>
      {label}
      <select name={name} className={control} required>
        <option value="">{m.group_prompt()}</option>
        {children}
      </select>
    </label>
  );
}
