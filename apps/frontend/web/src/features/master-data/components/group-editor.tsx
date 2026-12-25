import type { ClassGroup } from "@cendekia/api-client/roster";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";
import { Trail } from "@cendekia/ui/components/timeline-trail";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useQuery } from "@tanstack/react-query";
import type { FormEvent } from "react";

import { ListState } from "~/components/directory/directory-card";

import { classGroupsApi, type GroupWrite } from "../hooks/class-groups-api";
import { groupProblem } from "../model/group-problem";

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
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{group ? m.cs_class({ group: group.name }) : m.group_add()}</DialogTitle>
        </DialogHeader>
        <DialogBody className="flex flex-col gap-6">
          {group && (
            <section className="flex flex-col gap-4">
              <h3 className="text-md font-semibold">{m.group_teachers()}</h3>
              <ListState
                query={history}
                explain={groupProblem}
                empty={
                  history.data?.length === 0 ? (
                    <p className="text-sm text-muted-foreground">{m.group_history_empty()}</p>
                  ) : undefined
                }
              >
                {(rows) => (
                  <Trail
                    entries={rows.map((row, index) => ({
                      key: row.id,
                      who: props.teacher(row.staffId, row.staffName),
                      what: "",
                      when: formatDate(new Date(row.effectiveFrom)),
                      tone: index ? "default" : "success",
                    }))}
                  />
                )}
              </ListState>
            </section>
          )}
          {form && <GroupForm key={history.data?.length} {...props} />}
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" disabled={pending} onClick={onClose}>
            {form ? m.period_cancel() : m.dialog_close()}
          </Button>
          {form && (
            <Button
              variant="primary"
              className="sm:ml-auto"
              type="submit"
              form="group-editor"
              loading={pending}
            >
              {group ? m.group_assign() : m.period_save()}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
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
  const { errors, check, clear } = useFormCheck();
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!check(e.currentTarget) || pending) return;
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
  const people = teachers.map((person) => ({ value: person.id, label: person.fullName }));
  return (
    <form
      id="group-editor"
      noValidate
      onChange={() => {
        clear();
        onEdit();
      }}
      onSubmit={submit}
    >
      <fieldset className="flex min-w-0 flex-col gap-4" disabled={pending}>
        {group ? (
          <h3 className="text-md font-semibold">{m.group_assign()}</h3>
        ) : (
          <>
            <Field label={m.group_name()} error={errors.name}>
              <Input name="name" required maxLength={50} pattern=".*\S.*" />
            </Field>
            <Field label={m.group_grade()} error={errors.grade}>
              <Select
                name="grade"
                required
                placeholder={m.group_prompt()}
                options={grades.map((grade) => ({ value: grade.id, label: grade.name }))}
              />
            </Field>
          </>
        )}
        <Field label={m.group_teacher()} error={errors.staff}>
          <Select name="staff" required placeholder={m.group_prompt()} options={people} />
        </Field>
        {group && (
          <Field label={m.group_from()} error={errors.from}>
            <DatePicker name="from" required min={year.startsOn} max={year.endsOn} />
          </Field>
        )}
        {!!error && <Notice tone="danger" title={groupProblem(error)} />}
      </fieldset>
    </form>
  );
}
