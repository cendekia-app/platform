import type { StaffAssignment } from "@cendekia/api-client/people";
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
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";

import { useRepositories } from "~/providers/repositories";

import {
  field,
  identifiers,
  position,
  positions,
  registration,
  staffProblem,
  type StaffPermissions,
} from "../model/staff";
import type { StaffRepository, StaffWrite } from "../model/staff-repository";
import { row } from "./group-editor";
import { AssignmentFields, Lookup, Registration } from "./staff-fields";

export type Editor =
  | { kind: "create" }
  | { kind: "match" }
  | { kind: "detail"; id: string; fullName: string };
type Action = { kind: "change" | "end"; target: StaffAssignment };
type Props = {
  unit: string;
  editor: Editor;
  can: StaffPermissions;
  close: (success: boolean) => void;
};
type Match = Awaited<ReturnType<StaffRepository["match"]>>;

function change(data: FormData, editor: Editor, action?: Action, match?: Match): StaffWrite {
  if (editor.kind === "create") return { kind: "create", body: registration(data) };
  if (action?.kind === "end")
    return { kind: "end", target: action.target, endsOn: field(data, "endsOn") };
  if (action) return { kind: "change", target: action.target, position: position(data) };
  const first = { position: position(data), startsOn: field(data, "startsOn") };
  if (match) return { kind: "assign", body: { ...first, matchToken: match.matchToken } };
  if (editor.kind === "detail") return { kind: "assign", body: { ...first, staffId: editor.id } };
  throw new Error("missing match");
}

function useStaffForm({ unit, editor, close }: Props) {
  const { staff } = useRepositories();
  const client = useQueryClient();
  const key = useRef("");
  const [match, setMatch] = useState<Match>();
  const [action, setAction] = useState<Action>();
  const save = useMutation({
    gcTime: 0,
    retry: false,
    networkMode: "always",
    mutationFn: async (data: FormData) => {
      if (editor.kind === "match" && !match) {
        const kind = identifiers.find((k) => data.has(k));
        if (!kind) throw new Error("missing identifier");
        return staff!.match(unit, { [kind]: field(data, kind) });
      }
      key.current ||= crypto.randomUUID();
      await staff!.write(unit, change(data, editor, action, match), key.current);
      return undefined;
    },
    onSuccess: async (result) => {
      if (result) {
        setMatch(result);
        return;
      }
      await Promise.all(
        ["staff", "structure"].map((group) =>
          client.invalidateQueries({ queryKey: [group, unit] }),
        ),
      );
      close(true);
    },
  });
  function reset() {
    key.current = "";
    save.reset();
  }
  return {
    save,
    reset,
    match,
    action,
    select: (next: Action) => {
      reset();
      setAction(next);
    },
  };
}

function submitLabel(editor: Editor, match?: Match, action?: Action) {
  if (editor.kind === "match" && !match) return m.staff_find();
  if (editor.kind === "create") return m.entry_save();
  if (!action) return m.staff_assign();
  return action.kind === "end" ? m.staff_end() : m.staff_change();
}

export function StaffEditor(props: Props) {
  const { editor, unit, can, close } = props;
  const { save, reset, match, action, select } = useStaffForm(props);
  const lookup = editor.kind === "match" && !match;
  const submit = editor.kind !== "detail" || can.assign || action;
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !save.isPending) close(false);
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{editorTitle(editor)}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <form
            id="staff-editor"
            method="post"
            autoComplete="off"
            onChange={reset}
            onSubmit={(event) => {
              event.preventDefault();
              if (!save.isPending) save.mutate(new FormData(event.currentTarget));
            }}
          >
            <fieldset disabled={save.isPending} className="grid min-w-0 gap-4">
              {editor.kind === "detail" && (
                <History unit={unit} id={editor.id} can={can} select={select} />
              )}
              {editor.kind === "create" && <Registration />}
              {lookup && <Lookup />}
              {match && (
                <div>
                  <strong>{match.maskedName}</strong>
                  <p>{m.staff_confirm()}</p>
                </div>
              )}
              {!lookup && submit && <TaskFields key={action?.target.id ?? "add"} action={action} />}
              {save.isError && <p role="alert">{staffProblem(save.error)}</p>}
            </fieldset>
          </form>
        </DialogBody>
        <DialogFooter>
          <Button variant="secondary" disabled={save.isPending} onClick={() => close(false)}>
            {m.period_cancel()}
          </Button>
          {submit && (
            <Button type="submit" form="staff-editor" disabled={save.isPending}>
              {submitLabel(editor, match, action)}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function History({
  unit,
  id,
  can,
  select,
}: {
  unit: string;
  id: string;
  can: StaffPermissions;
  select: (action: Action) => void;
}) {
  const { staff } = useRepositories();
  const result = useQuery({
    queryKey: ["staff", unit, id],
    queryFn: () => staff!.history(unit, id),
    gcTime: 0,
  });
  if (result.isPending) return <output>{m.staff_loading()}</output>;
  if (result.isError) return <p role="alert">{staffProblem(result.error)}</p>;
  return (
    <ul className="grid gap-3">
      {result.data.map((target) => (
        <li key={target.id} className={row}>
          <div>
            <strong>{positions[target.position]()}</strong>
            <p>
              {formatDate(new Date(target.startsOn))}
              {target.endsOn && " – " + formatDate(new Date(target.endsOn))}
            </p>
          </div>
          {!target.endsOn && (
            <div className="flex flex-wrap gap-2">
              {can.change && (
                <Button
                  type="button"
                  variant="secondary"
                  onClick={() => select({ kind: "change", target })}
                >
                  {m.staff_change()}
                </Button>
              )}
              {can.end && (
                <Button
                  type="button"
                  variant="secondary"
                  onClick={() => select({ kind: "end", target })}
                >
                  {m.staff_end()}
                </Button>
              )}
            </div>
          )}
        </li>
      ))}
    </ul>
  );
}

function TaskFields({ action }: { action: Action | undefined }) {
  return (
    <>
      {" "}
      {action && (
        <h3>
          {action.kind === "end" ? m.staff_end() : m.staff_change()} ·{" "}
          {positions[action.target.position]()}
        </h3>
      )}
      {action?.kind === "end" ? (
        <label>
          {m.staff_finish()}
          <Input
            key={action.target.id}
            type="date"
            required
            name="endsOn"
            min={action.target.startsOn}
          />
        </label>
      ) : (
        <AssignmentFields key={action?.target.id ?? "add"} current={action?.target.position} />
      )}
    </>
  );
}

function editorTitle(editor: Editor) {
  return editor.kind === "detail"
    ? m.staff_manage({ name: editor.fullName })
    : editor.kind === "create"
      ? m.staff_add()
      : m.staff_find();
}
