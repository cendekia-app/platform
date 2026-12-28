import type { Grant, GrantItem, GrantItemForm } from "@cendekia/api-client/quality";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { NumberInput } from "@cendekia/ui/components/number-input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { FormDialog, type FormErrors } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { evaluationApi, grantApi, keys } from "../hooks/quality-api";
import { itemTotal, monthName, planWith } from "../model/grant";

const library = "library";
const none = "none";
const months = Array.from({ length: 12 }, (_, i) => ({
  value: String(i + 1),
  label: monthName(i + 1),
}));

const blank: GrantItemForm = {
  component: "",
  books: true,
  name: "",
  unit: "",
  quantity: 1,
  price: 0,
  firstMonth: 1,
  lastMonth: 1,
};

/** One need of the school. Each use says what belongs in it, so nobody has to know the regulation (UX-004). */
export function ItemDialog({
  unit,
  grant,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  grant: Grant;
  one?: GrantItem;
  onSaved: (saved: Grant) => void;
  onClose: () => void;
}) {
  const start = one ?? blank;
  const [component, setComponent] = useState(start.component);
  const [books, setBooks] = useState(start.books);
  const [size, setSize] = useState<Size>({
    quantity: start.quantity,
    price: start.price,
    firstMonth: start.firstMonth,
    lastMonth: start.lastMonth,
  });
  const [serves, serve] = useState(start.improvementId ?? none);
  const improvements = useImprovements(unit, grant.year);
  const example = grant.components.find(({ code }) => code === component)?.example;
  return (
    <FormDialog
      wide
      title={one ? m.bos_item_edit() : m.bos_item_add()}
      submit={m.acc_save()}
      send={(_key, form) => {
        return grantApi.plan(
          unit,
          grant,
          planWith(grant.items, {
            ...(one?.id && { id: one.id }),
            ...(serves !== none && { improvementId: serves }),
            ...size,
            component,
            name: formText(form, "name"),
            books: component === library && books,
            unit: formText(form, "unit"),
          }),
        );
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        const resize = (part: Partial<Size>) => {
          changed();
          setSize((old) => ({ ...old, ...part }));
        };
        return (
          <>
            <Field label={m.bos_component()} hint={example} error={errors.component}>
              <Select
                name="component"
                required
                placeholder={m.bos_component_pick()}
                value={component}
                onValueChange={(next) => {
                  changed();
                  setComponent(next);
                }}
                options={grant.components.map(({ code, name }) => ({ value: code, label: name }))}
              />
            </Field>
            {component === library && (
              <Field label={m.bos_books()} hint={m.bos_books_hint()}>
                <Segmented
                  fill
                  label={m.bos_books()}
                  value={books ? "books" : "other"}
                  onChange={(next) => {
                    changed();
                    setBooks(next === "books");
                  }}
                  options={[
                    { value: "books", label: m.bos_books_yes() },
                    { value: "other", label: m.bos_books_no() },
                  ]}
                />
              </Field>
            )}
            <Field label={m.bos_name()} error={errors.name}>
              <Input
                name="name"
                required
                maxLength={200}
                pattern=".*\S.*"
                placeholder={m.bos_name_example()}
                defaultValue={start.name}
              />
            </Field>
            <SizeFields {...{ errors, size }} unit={start.unit} onChange={resize} />
            {improvements.length > 0 && (
              <Field label={m.bos_serves()}>
                <Select
                  value={serves}
                  onValueChange={(next) => {
                    changed();
                    serve(next);
                  }}
                  options={[
                    { value: none, label: m.bos_serves_none() },
                    ...improvements.map(({ id, plan }) => ({ value: id, label: plan })),
                  ]}
                />
              </Field>
            )}
          </>
        );
      }}
    </FormDialog>
  );
}

type Size = Pick<GrantItem, "quantity" | "price" | "firstMonth" | "lastMonth">;

/** How many, for how much and in which months, with the total that comes out. */
function SizeFields({
  size,
  unit,
  errors,
  onChange,
}: {
  size: Size;
  unit: string;
  errors: FormErrors;
  onChange: (part: Partial<Size>) => void;
}) {
  return (
    <>
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label={m.bos_quantity()}>
          <NumberInput
            min={1}
            max={100_000}
            value={size.quantity}
            onValueChange={(quantity) => onChange({ quantity })}
          />
        </Field>
        <Field label={m.bos_unit()} error={errors.unit}>
          <Input
            name="unit"
            required
            maxLength={30}
            pattern=".*\S.*"
            placeholder={m.bos_unit_example()}
            defaultValue={unit}
          />
        </Field>
        <Field label={m.bos_from_month()}>
          <Select
            value={String(size.firstMonth)}
            onValueChange={(next) => {
              const firstMonth = Number(next);
              onChange({ firstMonth, lastMonth: Math.max(firstMonth, size.lastMonth) });
            }}
            options={months}
          />
        </Field>
        <Field label={m.bos_to_month()}>
          <Select
            value={String(size.lastMonth)}
            onValueChange={(next) => onChange({ lastMonth: Number(next) })}
            options={months.slice(size.firstMonth - 1)}
          />
        </Field>
      </div>
      <Field
        label={m.bos_price()}
        hint={size.price > 0 && m.bos_item_total({ amount: formatRupiah(itemTotal(size)) })}
        error={errors.price}
      >
        <RupiahInput
          name="price"
          required
          value={size.price}
          onValueChange={(price) => onChange({ price })}
        />
      </Field>
    </>
  );
}

/** What the school wants to improve, from the evaluations of the year of the grant and the one before. */
function useImprovements(unit: string, year: number) {
  const now = useQuery({
    queryKey: keys.evaluation(unit, year),
    queryFn: () => evaluationApi.one(unit, year),
  });
  const before = useQuery({
    queryKey: keys.evaluation(unit, year - 1),
    queryFn: () => evaluationApi.one(unit, year - 1),
  });
  return [...(now.data?.improvements ?? []), ...(before.data?.improvements ?? [])].filter(
    ({ cancelled }) => !cancelled,
  );
}
