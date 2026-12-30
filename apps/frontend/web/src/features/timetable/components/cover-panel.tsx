import type { CoverBlock, CoverForm, CoverSlot, Timetable } from "@cendekia/api-client/academic";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage, FormError, isClientError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { timetableApi } from "../hooks/timetable-api";
import { itemsOf, keyOf } from "../model/schedule";
import { lessonHours } from "./journal-sheet";

type Desk = { unit: string; year: string; timetable: Timetable };
const labels = {
  regular: m.cv_regular,
  vacant: m.cv_vacant,
  substitute: m.cv_substitute,
  swap: m.cv_swap,
};
const key = (s: CoverSlot) => [s.day, keyOf(s), s.firstHour].join("/");
function describe(table: Timetable, s: CoverSlot) {
  const item = itemsOf(table).get(keyOf(s));
  const row = table.classes.find((c) => c.classGroupId === item?.classGroupId);
  return [lessonHours(s), row?.classGroupName, item?.title, item?.staffName]
    .filter(Boolean)
    .join(" · ");
}
const coverKey = (unit: string, year: string, day: string) => [
  "academic",
  unit,
  "cover",
  year,
  day,
];

function useCover({ unit, year }: Desk, day: string, enabled = true) {
  return useQuery({
    queryKey: coverKey(unit, year, day),
    queryFn: () => timetableApi.cover(unit, year, day),
    enabled,
  });
}

export function CoverPanel(props: Desk & { day: string; onDay: (day: string) => void }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const { day, onDay } = props;
  const [editing, edit] = useState<CoverBlock>();
  const query = useCover(props, day);
  const client = useQueryClient();
  return (
    <Card>
      <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-4">
        <h2 className="font-medium">{m.cv_title()}</h2>
        <DatePicker label={m.ld_day()} value={day} today={today} onChange={onDay} />
      </div>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data && !query.data.items.length ? (
            <EmptyState title={m.cv_empty()} description={m.cv_empty_hint()} />
          ) : undefined
        }
      >
        {({ items }) => (
          <ul className="divide-y px-5 text-sm">
            {items
              .toSorted(
                (a, b) =>
                  Number(b.status === "vacant") - Number(a.status === "vacant") ||
                  a.slot.firstHour - b.slot.firstHour,
              )
              .map((row) => (
                <CoverRow
                  key={key(row.slot)}
                  row={row}
                  table={props.timetable}
                  today={today}
                  edit={() => edit(row)}
                />
              ))}
          </ul>
        )}
      </ListState>
      {editing && (
        <Arrange
          {...props}
          row={editing}
          save={async (body) => {
            try {
              return await timetableApi.saveCover(props.unit, props.year, editing.version, body);
            } catch (error) {
              if (isClientError(error) && error.status === 412) {
                edit(undefined);
                toast.error(errorMessage(error));
                await client.resetQueries({
                  queryKey: coverKey(props.unit, props.year, day),
                  exact: true,
                });
              }
              throw error;
            }
          }}
          onClose={() => edit(undefined)}
          onSaved={() => {
            edit(undefined);
            toast.success(m.cv_saved());
            void client.invalidateQueries({ queryKey: ["academic", props.unit] });
          }}
        />
      )}
    </Card>
  );
}

/** Nothing for a lesson that runs as scheduled. */
function State({ status, name }: { status: CoverBlock["status"]; name: string }) {
  if (status === "regular") return null;
  return (
    <Badge wrap className="mt-2" tone={status === "vacant" ? "warning" : "info"}>
      {status === "vacant"
        ? m.cv_vacant()
        : status === "swap"
          ? m.cv_exchange({ name })
          : m.cv_replacement({ name })}
    </Badge>
  );
}

function CoverRow({
  row,
  table,
  today,
  edit,
}: {
  row: CoverBlock;
  table: Timetable;
  today: string;
  edit: () => void;
}) {
  const item = itemsOf(table).get(keyOf(row.slot));
  const group = table.classes.find((c) => c.classGroupId === item?.classGroupId);
  const name = row.free.find((t) => t.id === row.replacement)?.name ?? m.tch_gone();
  const title = [group?.classGroupName, item?.subjectName, item?.group?.name]
    .filter(Boolean)
    .join(" · ");
  return (
    <li className="flex flex-col items-start gap-3 py-4 sm:flex-row sm:items-center">
      <div className="min-w-0 flex-1 wrap-anywhere">
        <p className="font-medium">{title}</p>
        <p className="text-muted-foreground">
          {[lessonHours(row.slot), item?.staffName ?? m.tch_gone()].join(" · ")}
        </p>
        <State status={row.status} name={name} />
      </div>
      {row.written ? (
        <span className="text-muted-foreground">{m.jrn_written()}</span>
      ) : (
        row.slot.day >= today && (
          <Button onClick={edit}>{row.canUndo ? m.cv_undo() : m.cv_edit()}</Button>
        )
      )}
    </li>
  );
}

type Editing = Desk & {
  row: CoverBlock;
  save: (body: CoverForm) => ReturnType<typeof timetableApi.saveCover>;
  onSaved: () => void;
  onClose: () => void;
};

function Arrange(props: Editing) {
  return props.row.canUndo ? <UndoDialog {...props} /> : <CoverDialog {...props} />;
}

function UndoDialog({ save, row, timetable, onSaved, onClose }: Editing) {
  return (
    <FormDialog
      title={m.cv_undo()}
      description={describe(timetable, row.slot)}
      submit={m.cv_undo()}
      onClose={onClose}
      onSaved={onSaved}
      send={() =>
        save({
          slot: row.slot,
          status: "regular",
          task: "",
        })
      }
    >
      {() => <p>{m.cv_restore()}</p>}
    </FormDialog>
  );
}

function CoverDialog(props: Editing) {
  const { save, row, timetable, onSaved, onClose } = props;
  const [status, setStatus] = useState<CoverForm["status"]>(
    row.status === "regular" || row.status === "swap" ? "vacant" : row.status,
  );
  const [teacher, setTeacher] = useState(row.replacement ?? "");
  const [date, setDate] = useState(row.slot.day);
  const [partner, setPartner] = useState("");
  const query = useCover(props, date, status === "swap");
  const options =
    query.data?.items.filter(
      (b) =>
        !b.written &&
        b.status === "regular" &&
        b.free.some((t) => t.id === row.slot.staffId) &&
        row.free.some((t) => t.id === b.slot.staffId),
    ) ?? [];
  const modes: CoverForm["status"][] =
    row.status === "regular"
      ? ["vacant", "substitute", "swap"]
      : row.status === "swap"
        ? ["vacant", "substitute"]
        : ["vacant", "substitute", "regular"];
  return (
    <FormDialog
      title={m.cv_title()}
      description={describe(timetable, row.slot)}
      submit={m.cv_save()}
      onSaved={onSaved}
      onClose={onClose}
      send={(_, form) => {
        const body: CoverForm = { slot: row.slot, status, task: formText(form, "task") };
        if (status === "substitute") {
          if (!teacher) throw new FormError(m.cv_pick());
          body.replacement = teacher;
        }
        if (status === "swap") {
          const selected = options.find((b) => key(b.slot) === partner);
          if (!selected) throw new FormError(m.cv_pick_partner());
          body.partner = selected.slot;
        }
        return save(body);
      }}
    >
      {(_, changed) => (
        <>
          <Field label={m.cv_action()}>
            <Select
              value={status}
              options={modes.map((value) => ({ value, label: labels[value]() }))}
              onValueChange={(value) => {
                changed();
                setStatus(modes.find((v) => v === value) ?? "vacant");
              }}
            />
          </Field>
          {status === "substitute" &&
            (row.free.length ? (
              <Field label={m.cv_substitute()}>
                <Select
                  value={teacher}
                  placeholder={m.cv_pick()}
                  options={row.free.map((t) => ({ value: t.id, label: t.name }))}
                  onValueChange={(v) => {
                    changed();
                    setTeacher(v);
                  }}
                />
              </Field>
            ) : (
              <p>{m.cv_busy()}</p>
            ))}
          {status === "swap" && (
            <>
              <DatePicker
                label={m.cv_date()}
                today={formatIsoDate(new Date())}
                value={date}
                onChange={(v) => {
                  changed();
                  setDate(v);
                  setPartner("");
                }}
              />
              <ListState query={query} explain={errorMessage}>
                {() =>
                  options.length ? (
                    <Field label={m.cv_partner()}>
                      <Select
                        value={partner}
                        placeholder={m.cv_pick_partner()}
                        options={options.map((b) => ({
                          value: key(b.slot),
                          label: describe(timetable, b.slot),
                        }))}
                        onValueChange={(v) => {
                          changed();
                          setPartner(v);
                        }}
                      />
                    </Field>
                  ) : (
                    <p>{m.cv_no_partner()}</p>
                  )
                }
              </ListState>
            </>
          )}
          {status !== "regular" && (
            <Field label={m.cv_task()} optional hint={m.cv_hint()}>
              <Textarea name="task" maxLength={300} rows={3} defaultValue={row.task} />
            </Field>
          )}
        </>
      )}
    </FormDialog>
  );
}
