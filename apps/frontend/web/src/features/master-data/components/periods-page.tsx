import { ApiError } from "@cendekia/api-client";
import { getListGradeLevelsQueryKey } from "@cendekia/api-client/roster";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogTitle,
  DialogFooter,
  DialogHeader,
} from "@cendekia/ui/components/dialog";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { ArchiveIcon, PencilSimpleIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient, useMutation } from "@tanstack/react-query";
import { useState, useRef } from "react";

import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";
import { useRepositories } from "~/providers/repositories";

import { parsePeriod, type Editor } from "../model/period-form";
import type { CalendarData, Change } from "../model/period-repository";

type Permissions = Record<Exclude<Change["kind"], "semester" | "seed"> | "readGrades", boolean>;
type Errors = Readonly<Record<string, string>>;
type Dates = { startsOn: string; endsOn: string };
function range(row: Dates) {
  return m.student_range({
    from: formatDate(new Date(row.startsOn)),
    to: formatDate(new Date(row.endsOn)),
  });
}
function dates(errors: Errors, i: number, record?: Dates) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Field label={m.period_start()} error={errors["date" + i]}>
        <DatePicker name={"date" + i} required defaultValue={record?.startsOn} />
      </Field>
      <Field label={m.period_end()} error={errors["date" + (i + 1)]}>
        <DatePicker name={"date" + (i + 1)} required defaultValue={record?.endsOn} />
      </Field>
    </div>
  );
}
function fields(editor: Editor, errors: Errors) {
  switch (editor.kind) {
    case "archive":
      return <p className="text-sm text-muted-foreground">{m.period_archive_hint()}</p>;
    case "activate":
      return <p className="text-sm text-muted-foreground">{m.period_activate_hint()}</p>;
    case "editYear":
    case "semester":
      return dates(errors, 0, editor.row);
    case "year":
      return (
        <>
          <Field label={m.period_year_name()} error={errors.name}>
            <Input name="name" required placeholder="2026/2027" />
          </Field>
          {dates(errors, 0)}
          {[1, 2].map((n) => (
            <fieldset key={n} className="min-w-0">
              <legend className="mb-3 text-md font-semibold">{m.period_term({ n })}</legend>
              {dates(errors, 2 * n)}
            </fieldset>
          ))}
        </>
      );
    case "grade":
    case "editGrade": {
      const grade = editor.kind === "editGrade" ? editor.row : undefined;
      return (
        <>
          <Field label={m.period_grade_name()} error={errors.name}>
            <Input name="name" required defaultValue={grade?.name} />
          </Field>
          {!grade && (
            <Field label={m.period_code()} hint={m.period_code_hint()} error={errors.code}>
              <Input
                name="code"
                required
                maxLength={20}
                pattern="[a-z0-9_]+"
                title={m.period_code_hint()}
              />
            </Field>
          )}
          <Field
            label={m.period_position()}
            hint={m.period_position_hint()}
            error={errors.position}
          >
            <Input
              name="position"
              type="number"
              min={1}
              max={99}
              required
              defaultValue={grade?.position}
            />
          </Field>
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

const parseProblem = {
  terms: m.period_terms,
  year: m.period_year_invalid,
  invalid: m.period_invalid,
};

export function PeriodsPage({ unit, can }: { unit: string | null; can: Permissions }) {
  const { editor, setEditor, error, setError, keyRef, save, query } = usePeriods(unit, can);
  const { errors, check, clear } = useFormCheck();
  function act(title: string, draft: Editor) {
    setError("");
    if (draft.kind === "seed") {
      keyRef.current ||= crypto.randomUUID();
      save.mutate({ kind: "seed", key: keyRef.current });
      return;
    }
    keyRef.current = crypto.randomUUID();
    setEditor({ title, draft });
  }
  function close() {
    if (save.isPending) return;
    setEditor(undefined);
    setError("");
    clear();
  }
  const add = unit && can.year && query.data && (
    <Button variant="primary" onClick={() => act(m.period_add_year(), { kind: "year" })}>
      <PlusIcon aria-hidden />
      {m.period_add_year()}
    </Button>
  );
  return (
    <Page>
      <PageHeader
        title={m.nav_school_years()}
        actions={add && <span className="contents max-sm:hidden">{add}</span>}
      />
      {!editor && error && <Notice tone="danger" title={error} />}
      <Block className="grid items-start gap-3 @4xl:grid-cols-3">
        {!unit ? (
          <div className="@4xl:col-span-3">
            <PageMessage>{m.period_choose()}</PageMessage>
          </div>
        ) : (
          <>
            <Card className={can.readGrades ? "@4xl:col-span-2" : "@4xl:col-span-3"}>
              <ListState
                query={query}
                explain={problem}
                empty={
                  query.data?.years.length === 0 ? (
                    <EmptyState title={m.period_empty()} description={m.period_empty_next()} />
                  ) : undefined
                }
              >
                {(data) => <Years data={data} can={can} act={act} />}
              </ListState>
            </Card>
            {can.readGrades && (
              <GradesCard query={query} can={can} act={act} seeding={save.isPending} />
            )}
          </>
        )}
      </Block>
      {add && <ActionDock>{add}</ActionDock>}
      <Dialog open={!!editor} onOpenChange={(open) => !open && close()}>
        {editor && (
          <EditorForm
            editor={editor}
            error={error}
            errors={errors}
            pending={save.isPending}
            close={close}
            onChange={() => {
              clear();
              keyRef.current = crypto.randomUUID();
              setError("");
            }}
            onSubmit={(form) => {
              if (!check(form)) return;
              const change = parsePeriod(editor.draft, new FormData(form), keyRef.current);
              if (typeof change === "string") setError(parseProblem[change]());
              else if (!save.isPending) save.mutate(change);
            }}
          />
        )}
      </Dialog>
    </Page>
  );
}

type Act = (title: string, draft: Editor) => void;

function GradesCard({
  query,
  can,
  act,
  seeding,
}: {
  query: ReturnType<typeof usePeriods>["query"];
  can: Permissions;
  act: Act;
  seeding: boolean;
}) {
  return (
    <Card>
      <CardHeader
        title={m.period_grades()}
        actions={
          can.grade &&
          query.data && (
            <Button
              size="icon"
              aria-label={m.period_add_grade()}
              onClick={() => act(m.period_add_grade(), { kind: "grade" })}
            >
              <PlusIcon aria-hidden />
            </Button>
          )
        }
      />
      <ListState
        query={query}
        explain={problem}
        empty={
          query.data?.grades.length === 0 ? (
            <EmptyState
              title={m.period_no_grade()}
              description={can.grade ? m.period_seed_hint() : undefined}
              action={
                can.grade && (
                  <Button loading={seeding} onClick={() => act(m.period_seed(), { kind: "seed" })}>
                    {m.period_seed()}
                  </Button>
                )
              }
            />
          ) : undefined
        }
      >
        {(data) => <Grades data={data} can={can} act={act} />}
      </ListState>
    </Card>
  );
}

function EditorForm({
  editor,
  error,
  errors,
  pending,
  close,
  onChange,
  onSubmit,
}: {
  editor: { title: string; draft: Editor };
  error: string;
  errors: Errors;
  pending: boolean;
  close: () => void;
  onChange: () => void;
  onSubmit: (form: HTMLFormElement) => void;
}) {
  return (
    <DialogContent aria-describedby={undefined}>
      <DialogHeader>
        <DialogTitle>{editor.title}</DialogTitle>
      </DialogHeader>
      <DialogBody>
        <form
          className="flex flex-col gap-4"
          id="period-editor"
          noValidate
          onChange={onChange}
          onSubmit={(event) => {
            event.preventDefault();
            onSubmit(event.currentTarget);
          }}
        >
          {fields(editor.draft, errors)}
          {error && <Notice tone="danger" title={error} />}
        </form>
      </DialogBody>
      <DialogFooter>
        <Button variant="ghost" disabled={pending} onClick={close}>
          {m.period_cancel()}
        </Button>
        <Button
          variant={editor.draft.kind === "archive" ? "danger" : "primary"}
          className="sm:ml-auto"
          type="submit"
          form="period-editor"
          loading={pending}
        >
          {editor.draft.kind === "activate"
            ? m.period_confirm_activate()
            : editor.draft.kind === "archive"
              ? m.period_confirm_archive()
              : m.period_save()}
        </Button>
      </DialogFooter>
    </DialogContent>
  );
}

type SectionProps = {
  data: CalendarData;
  can: Permissions;
  act: Act;
};

const yearStatus = {
  planned: { label: m.period_planned, tone: "neutral" },
  active: { label: m.period_active, tone: "success" },
  closed: { label: m.period_closed, tone: "neutral" },
} as const;

/** A pencil that names what it changes only to assistive technology; the row beside it says the rest. */
function EditButton({ label, onClick }: { label: string; onClick: () => void }) {
  return (
    <Button size="icon" variant="ghost" aria-label={label} onClick={onClick}>
      <PencilSimpleIcon aria-hidden />
    </Button>
  );
}

function Years({ data, can, act }: SectionProps) {
  const anyActive = data.years.some((year) => year.status === "active");
  return (
    <ul className="divide-y">
      {data.years.map((year) => {
        const editable = can.editYear && year.status !== "closed";
        const edit = m.period_edit({ name: year.name });
        const activate = m.period_activate({ name: year.name });
        return (
          <li key={year.id} className="flex flex-col gap-3 px-5 py-4">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
              <div className="min-w-40 flex-1">
                <h3 className="flex flex-wrap items-center gap-2 text-md font-semibold">
                  {year.name}
                  <Badge tone={yearStatus[year.status].tone}>
                    {yearStatus[year.status].label()}
                  </Badge>
                </h3>
                <p className="mt-0.5 text-sm text-muted-foreground tabular">{range(year)}</p>
              </div>
              {can.activate && year.status === "planned" && !anyActive && (
                <Button onClick={() => act(activate, { kind: "activate", row: year })}>
                  {activate}
                </Button>
              )}
              {editable && (
                <EditButton
                  label={edit}
                  onClick={() => act(edit, { kind: "editYear", row: year })}
                />
              )}
            </div>
            <ul className="grid gap-2 @2xl:grid-cols-2">
              {year.semesters.map((term) => {
                const name = m.period_term({ n: term.number });
                const change = m.period_edit({ name });
                return (
                  <li
                    key={term.id}
                    className="flex items-center gap-2 rounded-lg bg-subtle py-2 pr-2 pl-4 text-sm"
                  >
                    <div className="min-w-0 flex-1">
                      <p className="font-medium">{name}</p>
                      <p className="text-muted-foreground tabular">{range(term)}</p>
                    </div>
                    {editable && (
                      <EditButton
                        label={change}
                        onClick={() => act(change, { kind: "semester", row: term })}
                      />
                    )}
                  </li>
                );
              })}
            </ul>
          </li>
        );
      })}
    </ul>
  );
}

function Grades({ data, can, act }: SectionProps) {
  return (
    <ul className="divide-y">
      {data.grades.map((grade) => {
        const edit = m.period_edit({ name: grade.name });
        const archive = m.period_archive({ name: grade.name });
        return (
          <li key={grade.id} className="flex min-h-13 items-center gap-2 px-5 py-1.5 text-sm">
            <span className="w-6 shrink-0 text-muted-foreground tabular">{grade.position}</span>
            <span className="min-w-0 flex-1 font-medium wrap-anywhere">{grade.name}</span>
            {grade.archived ? (
              <Badge>{m.period_archived()}</Badge>
            ) : (
              <>
                {can.editGrade && (
                  <EditButton
                    label={edit}
                    onClick={() => act(edit, { kind: "editGrade", row: grade })}
                  />
                )}
                {can.archive && (
                  <Button
                    size="icon"
                    variant="ghost"
                    aria-label={archive}
                    onClick={() => act(archive, { kind: "archive", row: grade })}
                  >
                    <ArchiveIcon aria-hidden />
                  </Button>
                )}
              </>
            )}
          </li>
        );
      })}
    </ul>
  );
}
