import type { AssessmentForm, Gradebook } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { CopyIcon, PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { gradingApi, keys } from "../hooks/grading-api";

type Row = AssessmentForm & { key: string };
type Method = Gradebook["method"];

const most = 40;
const blank = (): Row => ({
  key: crypto.randomUUID(),
  kind: "topic",
  title: "",
  topic: "",
  weight: 1,
});

/** What is assessed this semester and how it adds up. A parallel class of the same teacher can lend its list. */
export function PlanSheet({
  unit,
  book,
  onSaved,
  onClose,
}: {
  unit: string;
  book: Gradebook;
  onSaved: (book: Gradebook) => void;
  onClose: () => void;
}) {
  const [method, setMethod] = useState<Method>(book.method);
  const [rows, setRows] = useState<Row[]>(() =>
    book.plan.length ? book.plan.map((a) => ({ ...a, key: a.id })) : [blank()],
  );
  const gone = book.plan.filter(({ id }) => !rows.some((row) => row.id === id)).length;
  return (
    <FormDialog
      wide
      title={m.grd_plan()}
      description={m.grd_plan_about()}
      submit={m.grd_plan_save()}
      send={(_, form) =>
        gradingApi.savePlan(unit, book, {
          method,
          passing: Number(formText(form, "passing")),
          assessments: rows.map(({ key, id, kind }) => ({
            ...(id ? { id } : {}),
            kind,
            title: formText(form, `${key}-title`),
            topic: formText(form, `${key}-topic`),
            weight: method === "weighted" ? Number(formText(form, `${key}-weight`)) : 1,
          })),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        const set = (next: Row[]) => {
          changed();
          setRows(next);
        };
        return (
          <>
            {book.plan.length === 0 && (
              <Copy
                unit={unit}
                book={book}
                onCopy={(from) => {
                  changed();
                  setMethod(from.method);
                  setRows(from.plan.map(({ id: _, ...a }) => ({ ...a, key: crypto.randomUUID() })));
                }}
              />
            )}
            <ol className="flex flex-col gap-4">
              {rows.map((row, index) => (
                <AssessmentFields
                  key={row.key}
                  row={row}
                  n={index + 1}
                  weighted={method === "weighted"}
                  errors={errors}
                  onKind={(kind) =>
                    set(rows.map((other) => (other.key === row.key ? { ...other, kind } : other)))
                  }
                  onRemove={
                    rows.length > 1
                      ? () => set(rows.filter(({ key }) => key !== row.key))
                      : undefined
                  }
                />
              ))}
            </ol>
            {gone > 0 && (
              <p role="alert" className="text-sm text-warning-ink">
                {m.grd_plan_remove_warn({ count: formatNumber(gone) })}
              </p>
            )}
            {rows.length < most && (
              <Button className="self-start" onClick={() => set([...rows, blank()])}>
                <PlusIcon aria-hidden />
                {m.grd_plan_add()}
              </Button>
            )}
            <div className="flex flex-col gap-5 border-t pt-5">
              <Field label={m.grd_plan_method()}>
                <ChoiceGroup
                  value={method}
                  onValueChange={(value) => {
                    changed();
                    setMethod(value as Method);
                  }}
                >
                  <ChoiceItem value="average">
                    <span className="block font-medium">{m.grd_plan_average()}</span>
                    <span className="block text-muted-foreground">{m.grd_plan_average_hint()}</span>
                  </ChoiceItem>
                  <ChoiceItem value="weighted">
                    <span className="block font-medium">{m.grd_plan_weighted()}</span>
                    <span className="block text-muted-foreground">
                      {m.grd_plan_weighted_hint()}
                    </span>
                  </ChoiceItem>
                </ChoiceGroup>
              </Field>
              <Field
                label={m.grd_plan_passing()}
                hint={m.grd_plan_passing_hint()}
                error={errors.passing}
              >
                <Input
                  name="passing"
                  required
                  inputMode="numeric"
                  maxLength={3}
                  pattern="[1-9][0-9]?|100"
                  title={m.grd_plan_weight_invalid()}
                  className="max-w-28 tabular"
                  defaultValue={book.passing}
                />
              </Field>
            </div>
          </>
        );
      }}
    </FormDialog>
  );
}

function AssessmentFields({
  row,
  n,
  weighted,
  errors,
  onKind,
  onRemove,
}: {
  row: Row;
  n: number;
  weighted: boolean;
  errors: Readonly<Record<string, string>>;
  onKind: (kind: Row["kind"]) => void;
  onRemove?: () => void;
}) {
  const { key } = row;
  return (
    <li className="flex flex-col gap-4 rounded-lg p-4 ring-1 ring-border">
      <div className="flex min-h-9 items-center justify-between gap-2">
        <h3 className="text-sm font-semibold">{m.grd_plan_nth({ n })}</h3>
        {onRemove && (
          <Button
            variant="ghost"
            size="icon"
            aria-label={m.grd_plan_remove({ n })}
            onClick={onRemove}
          >
            <TrashIcon aria-hidden />
          </Button>
        )}
      </div>
      <Field label={m.grd_plan_title()} error={errors[`${key}-title`]}>
        <Input
          name={`${key}-title`}
          required
          maxLength={60}
          pattern=".*\S.*"
          placeholder={m.grd_plan_title_example()}
          defaultValue={row.title}
        />
      </Field>
      <Field
        label={m.grd_plan_topic()}
        hint={n === 1 ? m.grd_plan_topic_hint() : undefined}
        error={errors[`${key}-topic`]}
      >
        <Input
          name={`${key}-topic`}
          required
          maxLength={200}
          pattern=".*\S.*"
          placeholder={m.grd_plan_topic_example()}
          defaultValue={row.topic}
        />
      </Field>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label={m.grd_plan_kind()}>
          <Select
            value={row.kind}
            onValueChange={(value) => onKind(value as Row["kind"])}
            options={[
              { value: "topic", label: m.grd_plan_kind_topic() },
              { value: "semester", label: m.grd_plan_kind_semester() },
            ]}
          />
        </Field>
        {weighted && (
          <Field label={m.grd_plan_weight()} error={errors[`${key}-weight`]}>
            <Input
              name={`${key}-weight`}
              required
              inputMode="numeric"
              maxLength={3}
              pattern="[1-9][0-9]?|100"
              title={m.grd_plan_weight_invalid()}
              className="tabular"
              defaultValue={row.weight}
            />
          </Field>
        )}
      </div>
    </li>
  );
}

function Copy({
  unit,
  book,
  onCopy,
}: {
  unit: string;
  book: Gradebook;
  onCopy: (from: Gradebook) => void;
}) {
  const books = useQuery({
    queryKey: keys.books(unit, book.semesterId),
    queryFn: () => gradingApi.books(unit, book.semesterId),
  });
  const parallel = (books.data ?? []).filter(
    (other) =>
      other.teachingId !== book.teachingId &&
      other.subjectName === book.subjectName &&
      other.assessments > 0,
  );
  const copy = useMutation({
    mutationFn: (teaching: string) => gradingApi.book(unit, book.semesterId, teaching),
    onSuccess: onCopy,
    onError: (error) => toast.error(errorMessage(error)),
  });
  if (!parallel.length) return null;
  return (
    <div className="flex flex-wrap gap-2">
      {parallel.map(({ teachingId, classGroupName }) => (
        <Button
          key={teachingId}
          loading={copy.isPending && copy.variables === teachingId}
          onClick={() => copy.mutate(teachingId)}
        >
          <CopyIcon aria-hidden />
          {m.grd_plan_copy({ name: classGroupName })}
        </Button>
      ))}
    </div>
  );
}
