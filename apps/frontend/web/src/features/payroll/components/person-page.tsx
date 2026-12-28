import type { PayComponent, PayOpening, PaySetup, PayTerms } from "@cendekia/api-client/payroll";
import { formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { NumberInput } from "@cendekia/ui/components/number-input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { ClockCounterClockwiseIcon, HandCoinsIcon, ReceiptIcon } from "@phosphor-icons/react";
import { useQueries, useQueryClient } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";
import { Check } from "~/components/forms/check";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";

import { keys, payApi } from "../hooks/pay-api";
import {
  changed,
  draftOf,
  emptyOpening,
  formOf,
  programmes,
  type SetupDraft,
} from "../model/setup";
import { taxStatuses, taxStatusLabel } from "../model/words";

type Props = {
  unit: string;
  canEdit: boolean;
  onDirty: (dirty: boolean) => void;
  onBack: () => void;
};
const amountIcon = <HandCoinsIcon />;
const taxIcon = <ReceiptIcon />;
const openingIcon = <ClockCounterClockwiseIcon />;

/** How one person is paid every month. */
export function PersonPage({ id, ...props }: Props & { id: string }) {
  const { unit, canEdit, onBack } = props;
  const [person, components] = useQueries({
    queries: [
      {
        queryKey: keys.person(unit, id),
        queryFn: () => payApi.person(unit, id),
        // A colleague's pay leaves memory with the screen, and never changes under the hands of who types.
        gcTime: 0,
        refetchOnWindowFocus: false,
      },
      { queryKey: keys.components(unit), queryFn: () => payApi.components(unit) },
    ],
  });
  if (!person.data || !components.data)
    return (
      <LoadingPage
        query={person.data ? components : person}
        title={m.pay_setup_title()}
        back={m.pay_back_staff()}
        onBack={onBack}
      />
    );
  const known = components.data.items;
  if (canEdit)
    return <PersonForm key={person.data.version} one={person.data} components={known} {...props} />;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.pay_back_staff()} onBack={onBack}>
            {person.data.name}
          </BackTitle>
        }
      />
      <Block>
        <PersonFacts one={person.data} components={known} />
      </Block>
    </Page>
  );
}

function PersonFacts({
  one: { setup },
  components,
}: {
  one: PaySetup;
  components: readonly PayComponent[];
}) {
  const nameOf = (id: string) => components.find((one) => one.id === id)?.name ?? "–";
  return (
    <Card>
      <CardBody>
        <Facts
          items={
            setup
              ? [
                  ...setup.amounts.map(({ componentId, amount }) => ({
                    label: nameOf(componentId),
                    value: formatRupiah(amount),
                  })),
                  { label: m.pay_tax_status(), value: taxStatusLabel(setup.terms.taxStatus) },
                  {
                    label: m.pay_employment_tax(),
                    value: setup.terms.permanent ? m.pay_permanent() : m.pay_not_permanent(),
                  },
                  { label: m.pay_bpjs(), value: programmes(setup.terms) },
                ]
              : [{ label: m.pay_setup_title(), value: m.pay_not_set() }]
          }
        />
      </CardBody>
    </Card>
  );
}

function PersonForm({
  one,
  components,
  unit,
  onDirty,
  onBack,
}: Props & { one: PaySetup; components: readonly PayComponent[] }) {
  const client = useQueryClient();
  const [draft, setDraft] = useState(() => draftOf(one));
  const command = useCommand<SetupDraft, PaySetup>({
    send: (_, next) => payApi.savePerson(unit, one, formOf(next)),
    done: (next) => {
      client.setQueryData(keys.person(unit, one.staffId), next);
      void client.invalidateQueries({ queryKey: keys.people(unit) });
      toast.success(m.pay_setup_saved());
    },
  });
  const dirty = changed(one, draft);
  const report = useEffectEvent(onDirty);
  useEffect(() => {
    report(dirty);
    return () => report(false);
  }, [dirty]);
  const edit = (next: Partial<SetupDraft>) => {
    command.changed();
    setDraft({ ...draft, ...next });
  };
  const used = components.filter(({ id, archived }) => !archived || draft.amounts[id]);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.pay_back_staff()} onBack={onBack}>
            {one.name}
          </BackTitle>
        }
        actions={
          <Button
            variant="primary"
            loading={command.busy}
            disabled={!dirty && one.setup !== undefined}
            onClick={() => command.run(draft)}
          >
            {m.pay_save()}
          </Button>
        }
      />
      <Failure text={command.failure} />
      <Block className="grid items-start gap-3 lg:grid-cols-2">
        <Card>
          <CardHeader icon={amountIcon} title={m.pay_amounts()} />
          <CardBody className="gap-4">
            {used.map(({ id, name, kind }) => (
              <Field
                key={id}
                label={name}
                hint={kind === "lesson" ? m.pay_per_lesson() : undefined}
              >
                <RupiahInput
                  value={draft.amounts[id] ?? 0}
                  onValueChange={(amount) => edit({ amounts: { ...draft.amounts, [id]: amount } })}
                />
              </Field>
            ))}
          </CardBody>
        </Card>
        <div className="flex flex-col gap-3">
          <TermsCard terms={draft.terms} onChange={(terms) => edit({ terms })} />
          <OpeningCard
            opening={draft.opening}
            onChange={(opening) => {
              const { opening: _, ...rest } = draft;
              command.changed();
              setDraft(opening ? { ...rest, opening } : rest);
            }}
          />
        </div>
      </Block>
    </Page>
  );
}

const joins = [
  ["health", m.pay_join_health],
  ["accident", m.pay_join_accident],
  ["oldAge", m.pay_join_old_age],
  ["pension", m.pay_join_pension],
] as const;

function TermsCard({ terms, onChange }: { terms: PayTerms; onChange: (terms: PayTerms) => void }) {
  return (
    <Card>
      <CardHeader icon={taxIcon} title={m.pay_terms()} />
      <CardBody className="gap-4">
        <Field label={m.pay_tax_status()} hint={m.pay_tax_status_hint()}>
          <Select
            value={terms.taxStatus}
            options={taxStatuses.map((value) => ({ value, label: taxStatusLabel(value) }))}
            onValueChange={(next) =>
              onChange({
                ...terms,
                taxStatus: taxStatuses.find((one) => one === next) ?? terms.taxStatus,
              })
            }
          />
        </Field>
        <Segmented<"yes" | "no">
          className="self-start"
          label={m.pay_employment_tax()}
          value={terms.permanent ? "yes" : "no"}
          onChange={(next) => onChange({ ...terms, permanent: next === "yes" })}
          options={[
            { value: "yes", label: m.pay_permanent() },
            { value: "no", label: m.pay_not_permanent() },
          ]}
        />
        <fieldset className="flex flex-col">
          <legend className="text-sm font-medium">{m.pay_joins()}</legend>
          {joins.map(([key, label]) => (
            <Check
              key={key}
              label={label()}
              checked={terms[key]}
              onChange={(next) => onChange({ ...terms, [key]: next })}
            />
          ))}
        </fieldset>
      </CardBody>
    </Card>
  );
}

const sums = [
  ["gross", m.pay_opening_gross],
  ["pension", m.pay_opening_pension],
  ["zakat", m.pay_kind_zakat],
  ["tax", m.pay_opening_tax],
] as const;

/** What this school paid earlier in the year, so that the tax of the year comes out right. */
function OpeningCard({
  opening,
  onChange,
}: {
  opening: PayOpening | undefined;
  onChange: (opening: PayOpening | undefined) => void;
}) {
  const [year] = useState(() => Number(formatIsoDate(new Date()).slice(0, 4)));
  return (
    <Card>
      <CardHeader icon={openingIcon} title={m.pay_opening()} />
      <CardBody className="gap-4">
        <Check
          label={m.pay_opening_ask()}
          checked={opening !== undefined}
          onChange={(next) => onChange(next ? emptyOpening(year) : undefined)}
        />
        {opening && (
          <>
            <div className="flex flex-wrap gap-4">
              <Field label={m.pay_opening_year()}>
                <NumberInput
                  min={year - 1}
                  max={year + 1}
                  value={opening.year}
                  onValueChange={(next) => onChange({ ...opening, year: next })}
                />
              </Field>
              <Field label={m.pay_opening_months()}>
                <NumberInput
                  min={1}
                  max={11}
                  value={opening.months}
                  onValueChange={(months) => onChange({ ...opening, months })}
                />
              </Field>
            </div>
            {sums.map(([key, label]) => (
              <Field key={key} label={label()}>
                <RupiahInput
                  value={opening[key]}
                  onValueChange={(next) => onChange({ ...opening, [key]: next })}
                />
              </Field>
            ))}
          </>
        )}
      </CardBody>
    </Card>
  );
}
