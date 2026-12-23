import { ApiError } from "@cendekia/api-client";
import { getListGradeLevelsQueryKey } from "@cendekia/api-client/roster";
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
import { useQuery, useQueryClient, useMutation } from "@tanstack/react-query";
import { useState, useRef } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";
import { useRepositories } from "~/providers/repositories";

import { parsePeriod, type Editor } from "../model/period-form";
import type { CalendarData, Change } from "../model/period-repository";

type Permissions = Record<Exclude<Change["kind"], "semester" | "seed"> | "readGrades", boolean>;
type Dates = { startsOn: string; endsOn: string };
function range(row: Dates) {
  return formatDate(new Date(row.startsOn)) + " – " + formatDate(new Date(row.endsOn));
}
function dates(i: number, record?: Dates) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      <label className="min-w-0">
        {m.period_start()}
        <Input name={"date" + i} type="date" required defaultValue={record?.startsOn} />
      </label>
      <label className="min-w-0">
        {m.period_end()}
        <Input name={"date" + (i + 1)} type="date" required defaultValue={record?.endsOn} />
      </label>
    </div>
  );
}
function fields(editor: Editor) {
  switch (editor.kind) {
    case "archive":
      return m.period_archive_hint();
    case "activate":
      return m.period_activate_hint();
    case "editYear":
    case "semester":
      return dates(0, editor.row);
    case "year":
      return (
        <>
          <label>
            {m.period_year_name()}
            <Input name="name" required placeholder="2026/2027" />
          </label>
          {dates(0)}
          {[1, 2].map((n) => (
            <fieldset key={n}>
              <legend>{m.period_term({ n })}</legend>
              {dates(2 * n)}
            </fieldset>
          ))}
        </>
      );
    case "grade":
    case "editGrade": {
      const grade = editor.kind === "editGrade" ? editor.row : undefined;
      return (
        <>
          {!grade && (
            <label>
              {m.period_code()}
              <Input name="code" required maxLength={20} pattern="[a-z0-9_]+" />
            </label>
          )}
          <label>
            {m.period_grade_name()}
            <Input name="name" required defaultValue={grade?.name} />
          </label>
          <label>
            {m.period_position()}
            <Input
              name="position"
              type="number"
              min={1}
              max={99}
              required
              defaultValue={grade?.position}
            />
          </label>
        </>
      );
    }
    default:
      return null;
  }
}
function problem(error: unknown) {
  if (error instanceof ApiError) {
    if (error.status === 412) return m.period_stale();
    if (error.status === 403) return m.period_denied();
    switch (error.type?.split("/").pop()) {
      case "grade-level-in-use":
        return m.period_used();
      case "enrolments-outside-dates":
        return m.period_outside();
      case "active-year-exists":
        return m.period_activate_hint();
      case "school-year-overlap":
        return m.period_overlap();
      case "semester-dates-invalid":
        return m.period_terms();
    }
    if (error.status === 422) return m.period_invalid();
  }
  return m.period_error();
}
const rowStyle = "flex flex-wrap items-center justify-between gap-2";
function usePeriods(unit: string | null, can: Permissions) {
  const { periods } = useRepositories();
  const client = useQueryClient();
  const queryKey = ["periods", unit, can.readGrades];
  const query = useQuery({
    queryKey,
    enabled: !!unit && !!periods,
    queryFn: () => periods!.read(unit!, can.readGrades),
  });
  const [editor, setEditor] = useState<{ title: string; draft: Editor }>();
  const [error, setError] = useState("");
  const keyRef = useRef("");
  const refresh = () => client.invalidateQueries({ queryKey: ["periods", unit] });
  const save = useMutation({
    mutationFn: (change: Change) => periods!.save(unit!, change),
    onSuccess: async () => {
      setEditor(undefined);
      setError("");
      keyRef.current = "";
      await Promise.all([
        refresh(),
        client.invalidateQueries({ queryKey: getListGradeLevelsQueryKey() }),
      ]);
    },
    onError: (reason) => {
      setError(problem(reason));
      if (reason instanceof ApiError && [403, 412].includes(reason.status)) {
        setEditor(undefined);
        void refresh();
      }
    },
  });
  return { editor, setEditor, error, setError, keyRef, save, query };
}

export function PeriodsPage({ unit, can }: { unit: string | null; can: Permissions }) {
  const { editor, setEditor, error, setError, keyRef, save, query } = usePeriods(unit, can);
  function action(title: string, draft: Editor) {
    return (
      <Button
        variant="secondary"
        disabled={save.isPending}
        onClick={() => {
          setError("");
          if (draft.kind === "seed") {
            keyRef.current ||= crypto.randomUUID();
            save.mutate({ kind: "seed", key: keyRef.current });
          } else {
            keyRef.current = crypto.randomUUID();
            setEditor({ title, draft });
          }
        }}
      >
        {title}
      </Button>
    );
  }
  const data = query.data;
  return (
    <Page>
      <PageHeader title={m.nav_school_years()} />
      {!editor && error && <p role="alert">{error}</p>}
      {!unit ? (
        <PageMessage>{m.period_choose()}</PageMessage>
      ) : query.isError ? (
        <p role="alert">
          {problem(query.error)}{" "}
          <Button onClick={() => void query.refetch()}>{m.period_retry()}</Button>
        </p>
      ) : !data ? (
        <p>{m.period_load()}</p>
      ) : (
        <Records data={data} can={can} action={action} />
      )}
      <Dialog
        open={!!editor}
        onOpenChange={(open) => {
          if (!open && !save.isPending) {
            setEditor(undefined);
            setError("");
          }
        }}
      >
        {editor && (
          <DialogContent>
            <DialogHeader>
              <DialogTitle>{editor.title}</DialogTitle>
            </DialogHeader>
            <DialogBody>
              <form
                className="grid gap-3"
                id="period-editor"
                onChange={() => {
                  keyRef.current = crypto.randomUUID();
                  setError("");
                }}
                onSubmit={(e) => {
                  e.preventDefault();
                  const change = parsePeriod(
                    editor.draft,
                    new FormData(e.currentTarget),
                    keyRef.current,
                  );
                  if (typeof change === "string")
                    setError(
                      change === "terms"
                        ? m.period_terms()
                        : change === "year"
                          ? m.period_year_invalid()
                          : m.period_invalid(),
                    );
                  else if (!save.isPending) save.mutate(change);
                }}
              >
                {fields(editor.draft)}
                {error && <p role="alert">{error}</p>}
              </form>
            </DialogBody>
            <DialogFooter>
              <Button
                variant="secondary"
                disabled={save.isPending}
                onClick={() => {
                  setEditor(undefined);
                  setError("");
                }}
              >
                {m.period_cancel()}
              </Button>
              <Button type="submit" form="period-editor" disabled={save.isPending}>
                {editor.draft.kind === "activate"
                  ? m.period_confirm_activate()
                  : editor.draft.kind === "archive"
                    ? m.period_confirm_archive()
                    : m.period_save()}
              </Button>
            </DialogFooter>
          </DialogContent>
        )}
      </Dialog>
    </Page>
  );
}

function Records({
  data,
  can,
  action,
}: {
  data: CalendarData;
  can: Permissions;
  action: (title: string, draft: Editor) => React.ReactNode;
}) {
  const status = { planned: m.period_planned, active: m.period_active, closed: m.period_closed };
  return (
    <>
      <Block className="flex flex-col gap-3">
        {can.year && <div>{action(m.period_add_year(), { kind: "year" })}</div>}
        {!data.years.length && <p>{m.period_empty()}</p>}
        {data.years.map((y) => (
          <Card key={y.id} sheetClassName="gap-3 p-4">
            <div className={rowStyle}>
              <div>
                <h2 className="font-semibold">
                  {y.name} · {status[y.status]()}
                </h2>
                {range(y)}
              </div>
              <div className="flex flex-wrap gap-2">
                {can.editYear &&
                  y.status !== "closed" &&
                  action(m.period_edit({ name: y.name }), { kind: "editYear", row: y })}
                {can.activate &&
                  y.status === "planned" &&
                  !data.years.some((item) => item.status === "active") &&
                  action(m.period_activate({ name: y.name }), { kind: "activate", row: y })}
              </div>
            </div>
            {y.semesters.map((s) => (
              <div className={rowStyle} key={s.id}>
                <span>
                  {m.period_term({ n: s.number })} · {range(s)}
                </span>
                {can.editYear &&
                  y.status !== "closed" &&
                  action(m.period_edit({ name: m.period_term({ n: s.number }) }), {
                    kind: "semester",
                    row: s,
                  })}
              </div>
            ))}
          </Card>
        ))}
      </Block>
      {can.readGrades && (
        <Block>
          <Card sheetClassName="gap-3 p-4">
            <div className={rowStyle}>
              <h2 className="font-semibold">{m.period_grades()}</h2>
              {can.grade && action(m.period_add_grade(), { kind: "grade" })}
            </div>
            {!data.grades.length && (
              <div className={rowStyle}>
                {m.period_no_grade()}
                {can.grade && action(m.period_seed(), { kind: "seed" })}
              </div>
            )}
            {data.grades.map((g) => (
              <div className={rowStyle} key={g.id}>
                <span className="break-all">
                  {g.position}. {g.name}
                </span>
                {g.archived ? (
                  m.period_archived()
                ) : (
                  <div className="flex flex-wrap gap-2">
                    {can.editGrade &&
                      action(m.period_edit({ name: g.name }), { kind: "editGrade", row: g })}
                    {can.archive &&
                      action(m.period_archive({ name: g.name }), { kind: "archive", row: g })}
                  </div>
                )}
              </div>
            ))}
          </Card>
        </Block>
      )}
    </>
  );
}
