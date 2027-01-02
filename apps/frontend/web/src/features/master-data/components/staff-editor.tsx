import type { StaffAssignment } from "@cendekia/api-client/people";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tags } from "@cendekia/ui/components/tag";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";

import { ListState } from "~/components/directory/directory-card";
import { CustomFieldsCard } from "~/components/forms/custom-fields-card";
import { positions } from "~/lib/positions";
import { useRepositories } from "~/providers/repositories";

import {
  field,
  identifiers,
  position,
  registration,
  staffProblem,
  type StaffPermissions,
} from "../model/staff";
import type { StaffRepository, StaffWrite } from "../model/staff-repository";
import { AssignmentFields, Lookup, Registration, type Errors } from "./staff-fields";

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
        const value = field(data, kind);
        switch (kind) {
          case "nik":
            return staff!.match(unit, { nik: value });
          case "nip":
            return staff!.match(unit, { nip: value });
          case "nuptk":
            return staff!.match(unit, { nuptk: value });
          case "email":
            return staff!.match(unit, { email: value });
        }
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
    select: (next: Action | undefined) => {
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

/** Registers a member of staff, finds one in the foundation, or keeps the tasks of one. */
export function StaffEditor(props: Props) {
  const { editor, unit, can, close } = props;
  const { save, reset, match, action, select } = useStaffForm(props);
  const { errors, check, clear } = useFormCheck();
  const lookup = editor.kind === "match" && !match;
  const submit = editor.kind !== "detail" || can.assign || action;
  return (
    <Sheet
      open
      onOpenChange={(open) => {
        if (!open && !save.isPending) close(false);
      }}
    >
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{editorTitle(editor)}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-6">
          <form
            id="staff-editor"
            method="post"
            autoComplete="off"
            noValidate
            onChange={() => {
              clear();
              reset();
            }}
            onSubmit={(event) => {
              event.preventDefault();
              if (check(event.currentTarget) && !save.isPending)
                save.mutate(new FormData(event.currentTarget));
            }}
          >
            <fieldset disabled={save.isPending} className="flex min-w-0 flex-col gap-6">
              {editor.kind === "detail" && !action && (
                <History unit={unit} id={editor.id} can={can} select={select} />
              )}
              {editor.kind === "create" && <Registration errors={errors} />}
              {lookup && <Lookup errors={errors} />}
              {match && (
                <Notice tone="success" title={match.maskedName}>
                  {m.staff_confirm()}
                </Notice>
              )}
              {!lookup && submit && (
                <TaskFields key={action?.target.id ?? "add"} action={action} errors={errors} />
              )}
              {save.isError && <Notice tone="danger" title={staffProblem(save.error)} />}
            </fieldset>
          </form>
          <Added {...props} action={action} />
        </SheetBody>
        <Footer
          action={action}
          pending={save.isPending}
          back={() => (action ? select(undefined) : close(false))}
          submit={submit ? submitLabel(editor, match, action) : undefined}
        />
      </SheetContent>
    </Sheet>
  );
}

/** What the school asks about its staff beyond the standard form. */
const Added = ({ editor, unit, can, action }: Props & { action: Action | undefined }) =>
  !action &&
  editor.kind === "detail" &&
  can.read && <CustomFieldsCard unit={unit} entity="staff" id={editor.id} canEdit={can.edit} />;

function Footer({
  action,
  pending,
  back,
  submit,
}: {
  action: Action | undefined;
  pending: boolean;
  back: () => void;
  /** Absent when there is nothing to send. */
  submit: string | undefined;
}) {
  return (
    <SheetFooter>
      <Button variant="ghost" disabled={pending} onClick={back}>
        {action ? m.student_back() : m.period_cancel()}
      </Button>
      {submit && (
        <Button
          variant={action?.kind === "end" ? "danger" : "primary"}
          className="sm:ml-auto"
          type="submit"
          form="staff-editor"
          loading={pending}
        >
          {submit}
        </Button>
      )}
    </SheetFooter>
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
  return (
    <ListState
      query={result}
      explain={staffProblem}
      empty={result.data?.length === 0 ? <EmptyState title={m.staff_inactive()} /> : undefined}
    >
      {(rows) => (
        <ul className="divide-y rounded-lg shadow-control">
          {rows.map((target) => (
            <li key={target.id} className="flex flex-wrap items-center gap-3 px-4 py-3 text-sm">
              <div className="min-w-40 flex-1">
                <span className="font-medium">{positions[target.position]()}</span>
                <Tags
                  items={[
                    target.endsOn
                      ? m.student_range({
                          from: formatDate(target.startsOn),
                          to: formatDate(target.endsOn),
                        })
                      : m.student_from({ from: formatDate(target.startsOn) }),
                  ]}
                />
              </div>
              {!target.endsOn && (
                <div className="flex flex-wrap gap-2 empty:hidden">
                  {can.change && (
                    <Button onClick={() => select({ kind: "change", target })}>
                      {m.staff_change()}
                    </Button>
                  )}
                  {can.end && (
                    <Button onClick={() => select({ kind: "end", target })}>{m.staff_end()}</Button>
                  )}
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
    </ListState>
  );
}

function TaskFields({ action, errors }: { action: Action | undefined; errors: Errors }) {
  return (
    <section className="flex flex-col gap-4">
      <h3 className="text-md font-semibold">
        {!action
          ? m.staff_assign()
          : action.kind === "end"
            ? m.staff_end_named({ position: positions[action.target.position]() })
            : m.staff_change_named({ position: positions[action.target.position]() })}
      </h3>
      {action?.kind === "end" ? (
        <Field label={m.staff_finish()} error={errors.endsOn}>
          <DatePicker required name="endsOn" min={action.target.startsOn} />
        </Field>
      ) : (
        <AssignmentFields current={action?.target.position} errors={errors} />
      )}
    </section>
  );
}

function editorTitle(editor: Editor) {
  if (editor.kind === "detail") return editor.fullName;
  return editor.kind === "create" ? m.staff_add() : m.staff_find();
}
