import type { MealService, MealPlan, MealSaved } from "@cendekia/api-client/meals";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { XIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { type FormStep, StepDialog } from "~/components/forms/step-dialog";
import { formText } from "~/lib/form-text";

import { meals } from "../api/services";
import { slots, total, sum, zero } from "../model/portions";
import { describe, slotText, sourceText, when } from "./fields";

type Options = {
  unit: string;
  today: string;
  initial: string;
  service?: MealService;
  copy?: boolean;
  close: () => void;
  done: (value: MealSaved, day: string) => void;
};
export function MenuPlan({ unit, today, initial, service, copy, close, done }: Options) {
  const old = service?.plan;
  const [day, pick] = useState(initial),
    [source, choose] = useState(old?.source ?? ""),
    [selected, set] = useState(old?.classes.map((c) => c.group) ?? []);
  const [alt, changeAlt] = useState(old?.alternative ?? "");
  const [extra, replace] = useState<Record<string, number>>(
    Object.fromEntries(old?.classes.map((c) => [c.group, c.count.special]) ?? []),
  );
  const classes = useClasses(unit, today);
  const byId = new Map(classes.data?.map((c) => [c.id, c]));
  const entry = (f: FormData): MealPlan => ({
    day,
    slot: formText(f, "slot") as MealPlan["slot"],
    source: source === "mbg" ? "mbg" : "kitchen",
    supplier: formText(f, "supplier"),
    menu: formText(f, "menu"),
    alternative: alt.trim(),
    classes: selected.map((group) => {
      const special = Number(f.get("special" + group));
      return { group, count: { special, regular: Number(f.get("total" + group)) - special } };
    }),
  });
  return (
    <StepDialog<MealSaved>
      title={copy ? m.mls_copy() : old ? m.mls_edit() : m.mls_create()}
      submit={m.mls_save()}
      onClose={close}
      onSaved={(value) => done(value, day)}
      send={(key, f) =>
        service && !copy
          ? meals(unit).change(service, key, { kind: "revise", body: entry(f) })
          : meals(unit).create(key, entry(f))
      }
      steps={[
        {
          key: "day",
          label: m.mls_menu(),
          missing: () => (!day || day < today ? m.mls_date_error() : undefined),
          fields: (errors, changed) => (
            <MenuFields {...{ errors, changed, today, day, pick, source, choose, old }} />
          ),
        },
        {
          key: "groups",
          label: m.mls_portion(),
          missing: () =>
            !selected.length
              ? m.mls_need_class()
              : selected.some((id) => !byId.has(id))
                ? m.mls_wrong_class()
                : undefined,
          fields: (errors, changed) => (
            <PortionFields
              {...{
                classes,
                errors,
                changed,
                byId,
                selected,
                set,
                service,
                extra,
                replace,
                alt,
                changeAlt,
              }}
            />
          ),
        },
      ]}
      review={(form) => {
        const plan = entry(form);
        return [
          { label: m.mls_date(), value: when(plan) },
          { label: m.mls_source(), value: sourceText(plan) },
          { label: m.mls_menu(), value: plan.menu },
          ...(plan.alternative ? [{ label: m.mls_alt(), value: plan.alternative }] : []),
          {
            label: m.mls_amount(),
            value: describe(plan.classes.map((c) => c.count).reduce(sum, zero)),
          },
          ...plan.classes.map((c, i) => ({
            label: byId.get(c.group)?.name ?? formatNumber(i + 1),
            value: describe(c.count),
          })),
        ];
      }}
    />
  );
}

function useClasses(unit: string, today: string) {
  return useQuery({
    queryKey: ["meals", unit, "classes", today],
    queryFn: () => meals(unit).groups(today),
    staleTime: Infinity,
    gcTime: 0,
  });
}
type FormFields = { errors: Parameters<FormStep["fields"]>[0]; changed: () => void };
function MenuFields({
  errors,
  changed,
  today,
  day,
  pick,
  source,
  choose,
  old,
}: FormFields & {
  today: string;
  day: string;
  pick: (v: string) => void;
  source: string;
  choose: (v: string) => void;
  old?: MealPlan;
}) {
  return (
    <>
      <Field label={m.mls_date()} error={errors.day}>
        <DatePicker
          name="day"
          today={today}
          min={today}
          required
          value={day}
          onChange={(d) => {
            pick(d);
            changed();
          }}
        />
      </Field>
      <Field label={m.mls_slot()} error={errors.slot}>
        <Select
          name="slot"
          required
          defaultValue={old?.slot}
          options={slots.map((value) => ({ value, label: slotText[value]() }))}
        />
      </Field>
      <Field label={m.mls_source()} error={errors.source}>
        <Select
          name="source"
          required
          value={source}
          onValueChange={(v) => {
            choose(v);
            changed();
          }}
          options={[
            { value: "kitchen", label: m.mls_kitchen() },
            { value: "mbg", label: m.mls_mbg_long() },
          ]}
        />
      </Field>
      {source === "mbg" && (
        <Field label={m.mls_supplier()} error={errors.supplier}>
          <Input name="supplier" maxLength={150} defaultValue={old?.supplier} required />
        </Field>
      )}
      <Field label={m.mls_menu()} error={errors.menu}>
        <Input name="menu" maxLength={400} defaultValue={old?.menu} required />
      </Field>
    </>
  );
}
type Group = NonNullable<ReturnType<typeof useClasses>["data"]>[number];
type Selection = { selected: string[]; set: (ids: string[]) => void; changed: () => void };
function ClassPicker({ groups, selected, set, changed }: Selection & { groups: Group[] }) {
  const available = groups.filter((g) => !selected.includes(g.id));
  return (
    <>
      {!groups.length && <p>{m.mls_no_class()}</p>}
      {available.length > 0 && (
        <>
          <Field label={m.mls_pick()}>
            <SearchSelect
              value=""
              options={available.map((g) => ({ value: g.id, label: g.name }))}
              onValueChange={(v) => {
                if (v) {
                  set([...selected, v]);
                  changed();
                }
              }}
            />
          </Field>
          {groups.length <= 250 && (
            <Button
              type="button"
              onClick={() => {
                set(groups.map((g) => g.id));
                changed();
              }}
            >
              {m.mls_select_all()}
            </Button>
          )}
        </>
      )}
    </>
  );
}
function PortionFields({
  classes,
  errors,
  changed,
  byId,
  selected,
  set,
  service,
  extra,
  replace,
  alt,
  changeAlt,
}: FormFields &
  Selection & {
    classes: ReturnType<typeof useClasses>;
    byId: Map<string, Group>;
    service?: MealService;
    extra: Record<string, number>;
    replace: (counts: Record<string, number>) => void;
    alt: string;
    changeAlt: (v: string) => void;
  }) {
  const old = service?.plan;
  return (
    <ListState query={classes} explain={errorMessage}>
      {(groups) => {
        return (
          <>
            <ClassPicker {...{ groups, selected, set, changed }} />
            {selected.length > 0 && (
              <p className="text-sm text-muted-foreground">{m.mls_split_hint()}</p>
            )}
            {selected.map((group) => {
              const g = byId.get(group);
              const previous = old?.classes.find((c) => c.group === group)?.count;
              const name =
                g?.name ?? service?.groups.find((c) => c.group === group)?.name ?? m.mls_class();
              return (
                <fieldset
                  key={group}
                  className="grid grid-cols-2 items-end gap-3 border-b pb-3 last:border-0"
                >
                  <div className="col-span-2 flex items-center justify-between gap-3">
                    <strong className="wrap-anywhere">{name}</strong>
                    <Button
                      type="button"
                      aria-label={m.mls_remove({ group: name })}
                      onClick={() => {
                        set(selected.filter((v) => v !== group));
                        changed();
                      }}
                    >
                      <XIcon />
                    </Button>
                  </div>
                  {g ? (
                    <>
                      <Field label={m.mls_amount()} error={errors["total" + group]}>
                        <Input
                          type="number"
                          inputMode="numeric"
                          name={"total" + group}
                          min={Math.max(1, extra[group] ?? 0)}
                          max={100000}
                          defaultValue={previous ? total(previous) : g.enrolledCount}
                          required
                        />
                      </Field>
                      <Field label={m.mls_special()} error={errors["special" + group]}>
                        <Input
                          type="number"
                          inputMode="numeric"
                          name={"special" + group}
                          min={0}
                          max={100000}
                          required
                          defaultValue={extra[group] ?? 0}
                          onChange={(e) =>
                            replace({ ...extra, [group]: Number(e.currentTarget.value) })
                          }
                        />
                      </Field>
                    </>
                  ) : (
                    <p className="col-span-2">{m.mls_wrong_class()}</p>
                  )}
                </fieldset>
              );
            })}
            <Field label={m.mls_alt()} hint={m.mls_alt_hint()} error={errors.alternative}>
              <Input
                name="alternative"
                maxLength={400}
                required={selected.some((id) => (extra[id] ?? 0) > 0)}
                value={alt}
                onChange={(e) => changeAlt(e.currentTarget.value)}
              />
            </Field>
          </>
        );
      }}
    </ListState>
  );
}
