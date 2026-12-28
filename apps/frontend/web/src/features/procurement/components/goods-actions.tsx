import type { GoodsRegister, SchoolGoods, SchoolPurchase } from "@cendekia/api-client/procurement";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery } from "@tanstack/react-query";
import { useRef, useState } from "react";

import { FormError, errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog, type FormErrors } from "~/components/forms/form-sheet";
import { StepDialog } from "~/components/forms/step-dialog";
import { formText } from "~/lib/form-text";

import { dateValue } from "../model/fields";
import { condition, receiptLines, roomEntries, staffName } from "../model/register";
import { type ActionProps, Condition, DateField, Quantity, TextField } from "./controls";

type Props = ActionProps & { data: GoodsRegister };
export type GoodsAction = "lend" | "return" | "move" | "retire" | "count" | "adjust";

export function goodsVerbs() {
  return {
    lend: m.prc_lend(),
    return: m.prc_return(),
    move: m.prc_move(),
    retire: m.prc_retire(),
    count: m.prc_count(),
    adjust: m.prc_adjust(),
  };
}

function Employee({
  data,
  borrow,
  initial,
  errors,
}: {
  data: GoodsRegister;
  borrow?: boolean;
  initial?: string;
  errors: FormErrors;
}) {
  return (
    <Field label={borrow ? m.prc_borrower() : m.prc_staff()} error={errors.staff}>
      <SearchSelect
        name="staff"
        required
        defaultValue={initial}
        placeholder={m.prc_select_staff()}
        options={data.staff.map((s) => ({ label: s.name, value: s.id }))}
      />
    </Field>
  );
}

function Place({
  data,
  errors,
  row,
}: {
  data: GoodsRegister;
  errors: FormErrors;
  row?: SchoolGoods;
}) {
  return (
    <>
      <Field label={m.prc_room()} error={errors.room}>
        <Input name="room" maxLength={100} required defaultValue={row?.registration.room} />
      </Field>
      <Employee data={data} errors={errors} initial={row?.registration.custodianId} />
    </>
  );
}

export function RoomImport({ data, api, today, done, close }: Props) {
  const [text, edit] = useState("");
  const table = roomEntries(
    text,
    Number(today.slice(0, 4)),
    data.items.map((g) => g.registration.code),
    conditionText(),
  );
  const issue = "bad" in table ? m.prc_bad_import({ line: formatNumber(table.bad) }) : undefined;
  const saved = useRef(new Set<string>());
  const keys = useRef(new Map<string, string>());
  const rows = "rows" in table ? table.rows : [];
  return (
    <StepDialog
      title={m.prc_import_goods()}
      description={m.prc_import_review()}
      onClose={close}
      submit={m.prc_register()}
      onSaved={() => done(m.prc_import_done({ count: formatNumber(saved.current.size) }))}
      steps={[
        {
          key: "place",
          label: m.prc_where(),
          fields: (errors) => <Place data={data} errors={errors} />,
        },
        {
          key: "table",
          label: m.prc_import_label(),
          missing: () => issue,
          fields: (errors) => (
            <>
              <Field
                label={m.prc_import_label()}
                hint={m.prc_import_hint()}
                error={errors.table ?? (text ? issue : undefined)}
              >
                <Textarea
                  name="table"
                  rows={6}
                  required
                  value={text}
                  onChange={(e) => edit(e.target.value)}
                  placeholder={m.prc_import_example()}
                />
              </Field>
              <p className="text-sm text-muted-foreground">{m.prc_import_source()}</p>
            </>
          ),
        },
      ]}
      review={(f) => [
        { label: m.prc_room(), value: formText(f, "room") },
        { label: m.prc_staff(), value: staffName(data.staff, formText(f, "staff")) },
        ...rows.map((r) => ({
          label: r.code,
          value:
            r.item +
            ", " +
            r.source +
            " (" +
            r.year +
            ") — " +
            (r.consumable
              ? formatNumber(r.quantity) + ", " + m.prc_minimum() + " " + formatNumber(r.minimum)
              : conditionText()[r.condition]),
        })),
      ]}
      send={async (_, f) => {
        if (!rows.length) throw new FormError(m.prc_import_invalid());
        // Each row is a separate registration. Stop at the first unconfirmed response.
        const register = async (index: number): Promise<void> => {
          const r = rows[index];
          if (!r) return;
          if (saved.current.has(r.code)) return register(index + 1);
          const entry = { ...r, room: formText(f, "room"), custodianId: formText(f, "staff") };
          const payload = JSON.stringify(entry);
          const key = keys.current.get(payload) ?? crypto.randomUUID();
          keys.current.set(payload, key);
          try {
            await api.registerSchoolGoods(key, entry);
            saved.current.add(r.code);
          } catch (error) {
            throw new FormError(
              m.prc_import_retry({
                count: formatNumber(saved.current.size),
                code: r.code,
                error: errorMessage(error),
              }),
            );
          }
          return register(index + 1);
        };
        return register(0);
      }}
    />
  );
}

function Identification({
  errors,
  award,
  year,
}: {
  errors: FormErrors;
  award: boolean;
  year: number;
}) {
  return (
    <>
      <Field label={m.prc_code()} error={errors.code} hint={m.prc_code_hint()}>
        <Input
          name="code"
          autoCapitalize="characters"
          required
          maxLength={40}
          pattern="[a-zA-Z0-9][a-zA-Z0-9.\/_\-]{0,39}"
          title={m.prc_code_hint()}
        />
      </Field>
      {!award && <TextField label={m.prc_item()} name="item" max={120} errors={errors} />}
      <TextField name="source" label={m.prc_source()} errors={errors} />
      <Quantity
        label={m.prc_year()}
        name="year"
        errors={errors}
        min={1900}
        max={year}
        initial={year}
      />
    </>
  );
}
function Placement({
  data,
  supply,
  award,
  errors,
}: {
  data: GoodsRegister;
  supply: boolean;
  award: boolean;
  errors: FormErrors;
}) {
  return (
    <>
      <Place data={data} errors={errors} />
      {supply ? (
        <>
          <Quantity
            label={m.prc_registration_fields()}
            name="quantity"
            errors={errors}
            min={award ? 1 : 0}
          />
          <Quantity label={m.prc_minimum()} name="minimum" errors={errors} />
        </>
      ) : (
        <Condition />
      )}
    </>
  );
}
function receivedItems(items: SchoolPurchase[]) {
  return items.flatMap((p) =>
    receiptLines(p)
      .filter((l) => l.accepted > 0)
      .map((l) => ({
        value: p.id + "/" + l.line,
        label: m.prc_source_item({
          item: l.item,
          ref: p.order?.reference ?? "",
          line: formatNumber(l.line),
        }),
        item: l.item,
        purchaseId: p.id,
        line: l.line,
      })),
  );
}
export function AddGoods({
  data,
  api,
  unit,
  purchasing,
  today,
  done,
  close,
}: Props & { unit: string; purchasing: boolean }) {
  const query = useQuery({
    queryKey: ["procurement", unit, "purchases"],
    queryFn: api.purchases,
    enabled: purchasing,
    gcTime: 0,
  });
  const [source, select] = useState("none");
  const [kind, set] = useState("asset");
  const supply = kind === "supply";
  const year = Number(today.slice(0, 4));
  const options = receivedItems(query.data?.items ?? []);
  const award = options.find((o) => o.value === source);
  const read = (f: FormData) => ({
    code: formText(f, "code").toUpperCase(),
    item: award?.item ?? formText(f, "item"),
    room: formText(f, "room"),
    custodianId: formText(f, "staff"),
    source: formText(f, "source"),
    year: Number(f.get("year")),
    condition: condition(formText(f, "condition")),
    consumable: supply,
    quantity: supply ? Number(f.get("quantity")) : 1,
    minimum: supply ? Number(f.get("minimum")) : 0,
    purchaseId: award?.purchaseId,
    line: award?.line,
  });
  return (
    <StepDialog
      title={m.prc_register()}
      onClose={close}
      submit={m.prc_register()}
      onSaved={() => done(m.prc_saved())}
      steps={[
        {
          key: "identity",
          label: m.prc_details(),
          fields: (errors, changed) => (
            <>
              <Field label={m.prc_kind()}>
                <Select
                  value={kind}
                  onValueChange={(v) => {
                    set(v);
                    changed();
                  }}
                  options={[
                    { value: "asset", label: m.prc_equipment() },
                    { value: "supply", label: m.prc_supply() },
                  ]}
                />
              </Field>
              {purchasing && (
                <ListState query={query} explain={errorMessage}>
                  {() =>
                    options.length ? (
                      <Field label={m.prc_link_order()}>
                        <SearchSelect
                          value={source}
                          onValueChange={(v) => {
                            select(v);
                            changed();
                          }}
                          options={[{ value: "none", label: m.prc_without_order() }, ...options]}
                        />
                      </Field>
                    ) : null
                  }
                </ListState>
              )}
              <Identification errors={errors} award={!!award} year={year} />
            </>
          ),
        },
        {
          key: "room",
          label: m.prc_where(),
          fields: (errors) => (
            <Placement data={data} supply={supply} award={!!award} errors={errors} />
          ),
        },
      ]}
      review={(form) => {
        const r = read(form);
        return [
          { label: m.prc_code(), value: r.code },
          { label: m.prc_item(), value: r.item },
          { label: m.prc_source(), value: r.source + " (" + r.year + ")" },
          { label: m.prc_room(), value: r.room },
          { label: m.prc_staff(), value: staffName(data.staff, r.custodianId) },
          ...(supply
            ? [
                { label: m.prc_stock(), value: formatNumber(r.quantity) },
                { label: m.prc_minimum(), value: formatNumber(r.minimum) },
              ]
            : [{ label: m.prc_condition(), value: conditionText()[r.condition] }]),
        ];
      }}
      send={(key, f) => api.registerSchoolGoods(key, read(f))}
    />
  );
}

export function conditionText() {
  return { good: m.prc_good(), repair: m.prc_repair(), broken: m.prc_broken() };
}

function Fields({
  row,
  data,
  errors,
  action,
}: {
  row: SchoolGoods;
  data: GoodsRegister;
  errors: FormErrors;
  action: GoodsAction;
}) {
  const r = row.registration;
  switch (action) {
    case "move":
      return <Place data={data} row={row} errors={errors} />;
    case "lend":
      return (
        <>
          <Employee data={data} errors={errors} borrow />
          <DateField label={m.prc_due_on()} name="dueOn" errors={errors} initial={data.today} />
        </>
      );
    case "return":
      return <Condition initial={r.condition} />;
    case "retire":
      return (
        <>
          <p className="text-sm">{m.prc_retire_hint()}</p>
          <TextField label={m.prc_retire_ref()} name="reference" errors={errors} />
          <TextField label={m.prc_retire_reason()} name="reason" max={300} errors={errors} />
        </>
      );
    case "count":
      return (
        <>
          <p className="text-sm">{m.prc_count_hint()}</p>
          <Quantity
            label={m.prc_qty()}
            name="quantity"
            max={r.consumable ? 100000 : 1}
            initial={r.quantity}
            errors={errors}
          />
          {!r.consumable && <Condition initial={r.condition} />}
          <TextField
            name="reason"
            label={m.prc_count_reason()}
            optional
            max={300}
            errors={errors}
          />
        </>
      );
    default:
      return (
        <>
          <Field label={m.prc_direction()}>
            <Select
              name="direction"
              defaultValue="out"
              options={[
                { value: "out", label: m.prc_outgoing() },
                { value: "in", label: m.prc_incoming() },
              ]}
            />
          </Field>
          <Quantity label={m.prc_qty()} name="quantity" min={1} errors={errors} />
          <TextField label={m.prc_note()} name="reason" max={300} errors={errors} />
        </>
      );
  }
}
export function GoodsForm({
  row,
  data,
  api,
  action,
  done,
  close,
}: Props & { row: SchoolGoods; action: GoodsAction }) {
  const title = goodsVerbs()[action];
  const r = row.registration;
  const messages = {
    move: m.prc_moved(),
    lend: m.prc_lent_done(),
    return: m.prc_returned(),
    count: m.prc_count_saved(),
    adjust: m.prc_adjusted(),
    retire: m.prc_retire_saved(),
  };
  function send(key: string, f: FormData) {
    const state = condition(formText(f, "condition"));
    const reason = formText(f, "reason");
    switch (action) {
      case "move":
        return api.moveSchoolGoods(key, row, {
          room: formText(f, "room"),
          custodianId: formText(f, "staff"),
        });
      case "lend":
        return api.lendSchoolGoods(key, row, {
          borrowerId: formText(f, "staff"),
          dueOn: dateValue(f, "dueOn"),
        });
      case "return":
        return api.returnSchoolGoods(key, row, { condition: state });
      case "count":
        return api.countSchoolGoods(key, row, {
          quantity: Number(f.get("quantity")),
          condition: state,
          reason: reason || undefined,
        });
      case "adjust":
        return api.adjustSchoolSupply(key, row, {
          incoming: f.get("direction") === "in",
          quantity: Number(f.get("quantity")),
          reason,
        });
      default:
        return api.retireSchoolGoods(key, row, { reference: formText(f, "reference"), reason });
    }
  }
  return (
    <FormDialog
      title={title}
      description={r.item + " (" + r.code + ")"}
      submit={title}
      send={send}
      onClose={close}
      onSaved={() => done(messages[action])}
    >
      {(errors) => <Fields errors={errors} row={row} data={data} action={action} />}
    </FormDialog>
  );
}
