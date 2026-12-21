import { ApiError } from "@cendekia/api-client";
import { getListClassGroupsQueryKey, type ClassGroup } from "@cendekia/api-client/roster";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogTitle,
  DialogFooter,
  DialogHeader,
} from "@cendekia/ui/components/dialog";
import { Input } from "@cendekia/ui/components/input";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, useRef } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";

import { classGroupsApi, type GroupWrite } from "../hooks/class-groups-api";

type Permissions = { create: boolean; assign: boolean; staff: boolean };
const control = "block h-10 w-full min-w-0 rounded-lg bg-card px-3 shadow-control";
const row = "flex flex-wrap items-center justify-between gap-3";
function message(error: unknown) {
  if (error instanceof ApiError) {
    if (error.status === 403) return m.period_denied();
    switch (error.type?.split("/").pop()) {
      case "class-group-name-taken":
        return m.group_duplicate();
      case "staff-not-assignable":
        return m.group_unavailable();
      case "homeroom-date-invalid":
        return m.group_date();
      case "school-year-closed":
      case "grade-level-archived":
        return m.group_invalid();
    }
    if (error.status === 422) return m.period_invalid();
  }
  return m.period_error();
}

export function ClassGroupsPage({ unit, can }: { unit: string | null; can: Permissions }) {
  return (
    <Page>
      <PageHeader title={m.nav_class_groups()} />
      <Block className="grid gap-4">
        {unit ? <Groups unit={unit} can={can} /> : <p>{m.group_choose()}</p>}
      </Block>
    </Page>
  );
}

function Groups({ unit, can }: { unit: string; can: Permissions }) {
  const client = useQueryClient();
  const [selection, setSelection] = useState("");
  const [editor, setEditor] = useState<"new" | ClassGroup>();
  const key = useRef("");
  const options = useQuery({
    queryKey: ["structure", unit, "options", can.staff],
    queryFn: () => classGroupsApi.options(unit, can.staff),
  });
  const years = options.data?.years ?? [];
  const year =
    years.find((y) => y.id === selection) ?? years.find((y) => y.status === "active") ?? years[0];
  const grades = options.data?.grades ?? [];
  const staff = options.data?.staff ?? [];
  const teachers = staff.filter((person) => person.positions.length);
  function teacher(id?: string, name?: string) {
    return id
      ? (name ?? staff.find((s) => s.id === id)?.fullName ?? m.group_unknown())
      : m.group_cleared();
  }
  const groups = useQuery({
    queryKey: ["structure", unit, "groups", year?.id],
    queryFn: () => classGroupsApi.groups(unit, year?.id ?? ""),
    enabled: !!year,
  });
  const group = editor === "new" ? undefined : editor;
  const history = useQuery({
    queryKey: ["structure", unit, "history", group?.id],
    queryFn: () => classGroupsApi.history(unit, group?.id ?? ""),
    enabled: !!group,
  });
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
  function open(next?: "new" | ClassGroup) {
    if (save.isPending) return;
    key.current = crypto.randomUUID();
    save.reset();
    setEditor(next);
  }
  if (options.isError || groups.isError)
    return (
      <>
        <p role="alert">{message(options.error ?? groups.error)}</p>
        <Button onClick={() => void client.invalidateQueries({ queryKey: ["structure", unit] })}>
          {m.period_retry()}
        </Button>
      </>
    );
  if (options.isPending) return <p>{m.group_loading()}</p>;
  if (!year) return <p>{m.period_empty()}</p>;
  const available = grades.filter((g) => !g.archived);
  const create = year.status !== "closed" && can.create && can.staff;
  const assign = year.status !== "closed" && can.assign && can.staff && teachers.length > 0;
  const form = editor === "new" || (assign && history.isSuccess);
  return (
    <>
      <div className={row}>
        <label>
          {m.group_year()}
          <select
            className={control}
            value={year.id}
            onChange={(e) => setSelection(e.target.value)}
          >
            {years.map((y) => (
              <option key={y.id} value={y.id}>
                {y.name}
              </option>
            ))}
          </select>
        </label>
        {create &&
          (available.length && teachers.length ? (
            <Button onClick={() => open("new")}>{m.group_add()}</Button>
          ) : (
            <p>{m.group_start()}</p>
          ))}
      </div>
      {groups.isPending ? (
        <p>{m.group_loading()}</p>
      ) : groups.data.length === 0 ? (
        <p>{m.group_empty()}</p>
      ) : (
        <Card className="gap-0 divide-y py-0">
          {groups.data.map((g) => (
            <div key={g.id} className={row + " p-4"}>
              <div className="min-w-0 wrap-anywhere">
                <h2 className="font-semibold">{g.name}</h2>
                <p className="text-muted-foreground">
                  {teacher(g.homeroomStaffId, g.homeroomStaffName)}
                </p>
              </div>
              <Button variant="secondary" onClick={() => open(g)}>
                {m.group_history({ name: g.name })}
              </Button>
            </div>
          ))}
        </Card>
      )}
      <Dialog
        open={!!editor}
        onOpenChange={(visible) => {
          if (!visible) open();
        }}
      >
        {editor && (
          <DialogContent>
            <DialogHeader>
              <DialogTitle>
                {group ? m.group_history({ name: group.name }) : m.group_add()}
              </DialogTitle>
            </DialogHeader>
            <DialogBody>
              {group &&
                (history.isError ? (
                  <p role="alert">{message(history.error)}</p>
                ) : history.isPending ? (
                  <p>{m.group_loading()}</p>
                ) : history.data.length === 0 ? (
                  <p>{m.group_history_empty()}</p>
                ) : (
                  <ol className="mb-4 divide-y">
                    {history.data.map((h) => (
                      <li className={row + " py-2"} key={h.id}>
                        <strong>{teacher(h.staffId, h.staffName)}</strong>
                        <time dateTime={h.effectiveFrom}>
                          {formatDate(new Date(h.effectiveFrom))}
                        </time>
                      </li>
                    ))}
                  </ol>
                ))}
              {form && (
                <form
                  id="group-editor"
                  key={history.data?.length}
                  className="grid gap-3"
                  onChange={() => {
                    if (!save.isPending) {
                      key.current = crypto.randomUUID();
                      save.reset();
                    }
                  }}
                  onSubmit={(e) => {
                    e.preventDefault();
                    if (save.isPending) return;
                    const fields = new FormData(e.currentTarget);
                    const field = (name: string) => {
                      const value = fields.get(name);
                      return typeof value === "string" ? value.trim() : "";
                    };
                    const staffId = field("staff");
                    save.mutate(
                      group
                        ? {
                            kind: "assign",
                            id: group.id,
                            key: key.current,
                            body: { staffId, effectiveFrom: field("from") },
                          }
                        : {
                            kind: "create",
                            key: key.current,
                            body: {
                              schoolYearId: year.id,
                              gradeLevelId: field("grade"),
                              name: field("name"),
                              homeroomStaffId: staffId,
                            },
                          },
                    );
                  }}
                >
                  <fieldset className="grid min-w-0 gap-3" disabled={save.isPending}>
                    {!group && (
                      <>
                        <label>
                          {m.group_name()}
                          <Input name="name" required maxLength={50} pattern=".*\S.*" />
                        </label>
                        <label>
                          {m.group_grade()}
                          <select name="grade" className={control} required>
                            <option value="">{m.group_prompt()}</option>
                            {available.map((g) => (
                              <option key={g.id} value={g.id}>
                                {g.name}
                              </option>
                            ))}
                          </select>
                        </label>
                      </>
                    )}
                    <label>
                      {m.group_teacher()}
                      <select name="staff" className={control} required>
                        <option value="">{m.group_prompt()}</option>
                        {teachers.map((s) => (
                          <option key={s.id} value={s.id}>
                            {s.fullName}
                          </option>
                        ))}
                      </select>
                    </label>
                    {group && (
                      <label>
                        {m.group_from()}
                        <Input
                          type="date"
                          name="from"
                          required
                          min={year.startsOn}
                          max={year.endsOn}
                        />
                      </label>
                    )}
                  </fieldset>
                  {save.isError && <p role="alert">{message(save.error)}</p>}
                </form>
              )}
            </DialogBody>
            <DialogFooter>
              <Button variant="secondary" disabled={save.isPending} onClick={() => open()}>
                {m.period_cancel()}
              </Button>
              {form && (
                <Button type="submit" form="group-editor" disabled={save.isPending}>
                  {group ? m.group_assign() : m.period_save()}
                </Button>
              )}
            </DialogFooter>
          </DialogContent>
        )}
      </Dialog>
    </>
  );
}
