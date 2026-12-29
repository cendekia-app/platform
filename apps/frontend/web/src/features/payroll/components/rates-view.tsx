import type { NationalPayRate, PayRates, SchoolPayRates } from "@cendekia/api-client/payroll";
import { formatDate, formatCalendarMonth, formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { Block } from "@cendekia/ui/components/page";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { BankIcon, PlusIcon, ScalesIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { keys, payApi } from "../hooks/pay-api";
import { ratesDue, rateMonths } from "../model/rates";
import { percent } from "../model/words";

const schoolIcon = <BankIcon />;
const nationalIcon = <ScalesIcon />;
const nationalLabel: Record<NationalPayRate["kind"], () => string> = {
  income_tax: m.pay_tax,
  health: m.pay_bpjs_health,
  work: m.pay_bpjs_work,
};

/** Every rate the school pays by, with where it comes from. */
export function RatesView({ unit, canEdit }: { unit: string; canEdit: boolean }) {
  const client = useQueryClient();
  const [editing, edit] = useState<SchoolPayRates | "new">();
  const [today] = useState(() => formatIsoDate(new Date()));
  const query = useQuery({ queryKey: keys.rates(unit), queryFn: () => payApi.rates(unit) });
  if (!query.data)
    return (
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {() => null}
          </ListState>
        </Card>
      </Block>
    );
  const { school, national, rules } = query.data;
  return (
    <>
      {ratesDue(school, today) && (
        <Notice tone="warning" title={m.pay_rates_due({ year: today.slice(0, 4) })}>
          {m.pay_rates_due_hint()}
        </Notice>
      )}
      <Block className="grid items-start gap-3 lg:grid-cols-2">
        <Card>
          <CardHeader
            icon={schoolIcon}
            title={m.pay_school_rates()}
            actions={
              canEdit && (
                <Button onClick={() => edit("new")}>
                  <PlusIcon aria-hidden />
                  {m.pay_add_rates()}
                </Button>
              )
            }
          />
          {school.length === 0 ? (
            <EmptyState title={m.pay_rates_empty()} description={m.pay_rates_empty_hint()} />
          ) : (
            <DataList
              columns={[
                { label: m.pay_from_month(), main: true },
                { label: m.pay_jkk_short(), width: "w-20", align: "right", hide: "@md" },
                { label: m.pay_minimum_wage(), width: "w-32", align: "right", hide: "@xl" },
                { label: m.pay_ceiling_short(), width: "w-36", align: "right", strong: true },
              ]}
              rows={school.map((one) => ({
                key: one.month,
                onClick: canEdit ? () => edit(one) : undefined,
                cells: [
                  formatCalendarMonth(one.month),
                  percent(one.accidentRate),
                  formatRupiah(one.minimumWage),
                  formatRupiah(one.pensionCeiling),
                ],
              }))}
            />
          )}
        </Card>
        <Card>
          <CardHeader icon={nationalIcon} title={m.pay_national_rates()} />
          <CardBody className="gap-5">
            {rules && (
              <Facts
                items={[
                  { label: m.pay_jkn(), value: shared(rules.health) },
                  { label: m.pay_jkn_ceiling(), value: formatRupiah(rules.healthCeiling) },
                  { label: m.pay_jht(), value: shared(rules.oldAge) },
                  { label: m.pay_jp(), value: shared(rules.pension) },
                  { label: m.pay_jkm(), value: m.pay_rate_school({ rate: percent(rules.death) }) },
                ]}
              />
            )}
            <ul className="flex flex-col gap-3 text-sm">
              {national.map(({ kind, from, source, url }) => (
                <li key={`${kind}${from}`} className="flex flex-col">
                  <span className="font-medium">{nationalLabel[kind]()}</span>
                  <a
                    href={url}
                    target="_blank"
                    rel="noreferrer"
                    className="text-primary underline-offset-2 hover:underline"
                  >
                    {source}
                  </a>
                  <span className="text-muted-foreground">
                    {m.pay_in_force_since({ day: formatDate(from) })}
                  </span>
                </li>
              ))}
            </ul>
          </CardBody>
        </Card>
      </Block>
      {editing && (
        <RatesSheet
          {...{ unit, today, rates: query.data }}
          {...(editing === "new" ? {} : { entry: editing })}
          onSaved={(next) => {
            client.setQueryData(keys.rates(unit), next);
            edit(undefined);
            toast.success(m.pay_rates_saved());
          }}
          onClose={() => {
            edit(undefined);
            void query.refetch();
          }}
        />
      )}
    </>
  );
}

const shared = ({ employer, worker }: { employer: number; worker: number }) =>
  m.pay_rate_shared({ school: percent(employer), staff: percent(worker) });

/** What BPJS and the region set for this school, from a month on. */
function RatesSheet({
  unit,
  today,
  rates: { rules, school },
  entry,
  onSaved,
  onClose,
}: {
  unit: string;
  today: string;
  rates: PayRates;
  entry?: SchoolPayRates;
  onSaved: (next: PayRates) => void;
  onClose: () => void;
}) {
  const months = rateMonths(school, today);
  // A new entry starts from the last one, because mostly one number changes.
  const from = entry ?? school[0];
  const [month, setMonth] = useState(entry?.month ?? months[0] ?? "");
  const [accidentRate, setAccident] = useState(from?.accidentRate ?? rules?.accident[0] ?? 0);
  const [pensionCeiling, setCeiling] = useState(from?.pensionCeiling ?? 0);
  const [minimumWage, setWage] = useState(from?.minimumWage ?? 0);
  return (
    <FormDialog
      title={entry ? m.pay_edit_rates() : m.pay_add_rates()}
      submit={m.pay_save()}
      send={(_, form) =>
        payApi.saveRates(
          unit,
          { month, version: entry?.version ?? 1 },
          { accidentRate, pensionCeiling, minimumWage, source: formText(form, "source") },
        )
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        const put =
          <T,>(set: (value: T) => void) =>
          (value: T) => {
            changed();
            set(value);
          };
        return (
          <>
            <Field label={m.pay_from_month()}>
              <Select
                value={month}
                disabled={entry !== undefined}
                options={(entry ? [entry.month] : months).map((value) => ({
                  value,
                  label: formatCalendarMonth(value),
                }))}
                onValueChange={put(setMonth)}
              />
            </Field>
            <Field label={m.pay_jkk_rate()} hint={m.pay_jkk_hint()}>
              <Select
                value={String(accidentRate)}
                options={(rules?.accident ?? []).map((rate) => ({
                  value: String(rate),
                  label: percent(rate),
                }))}
                onValueChange={(next) => put(setAccident)(Number(next))}
              />
            </Field>
            <Field label={m.pay_ceiling()} hint={m.pay_ceiling_hint()}>
              <RupiahInput value={pensionCeiling} onValueChange={put(setCeiling)} />
            </Field>
            <Field label={m.pay_minimum_wage_long()} hint={m.pay_minimum_wage_hint()}>
              <RupiahInput value={minimumWage} onValueChange={put(setWage)} />
            </Field>
            <Field label={m.pay_source()} error={errors.source}>
              <Input
                name="source"
                required
                maxLength={300}
                pattern=".*\S.*"
                defaultValue={entry?.source}
                placeholder={m.pay_source_example()}
              />
            </Field>
          </>
        );
      }}
    </FormDialog>
  );
}
