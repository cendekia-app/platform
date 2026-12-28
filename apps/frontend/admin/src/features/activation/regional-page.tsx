import {
  listRegionalChecks,
  recordRegionalCheck,
  type RegionalCheck,
} from "@cendekia/api-client/finance";
import { RecordRegionalCheckBody } from "@cendekia/contracts/finance";
import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Textarea } from "@cendekia/ui/components/textarea";
import { MapPinIcon } from "@heroicons/react/24/outline";
import { useState } from "react";

import { DetailSheet, Section } from "~/components/detail-sheet";
import { FormDialog, text } from "~/components/form-dialog";
import { ChoiceField, UnitField } from "~/components/record-fields";
import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { ok, readOptions, Refusal, writeOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { usePages } from "~/lib/use-pages";

import { regionalStatus } from "./model/regional";

const outcomes = {
  no_ban_found: m.regional_clear,
  ban_found: m.regional_ban,
  unresolved: m.regional_unresolved,
};
const states: Record<
  ReturnType<typeof regionalStatus>,
  { label: () => string; tone: BadgeTone }
> = {
  no_ban_found: { label: m.regional_clear, tone: "success" },
  ban_found: { label: m.regional_ban, tone: "danger" },
  unresolved: { label: m.regional_unresolved, tone: "warning" },
  expired: { label: m.regional_expired, tone: "warning" },
  future: { label: m.regional_future, tone: "neutral" },
};

/** Whether the district lets a school hold students' savings; checked per school and again before it expires. */
export function RegionalPage() {
  const [unit, setUnit] = useState("");
  return (
    <Page>
      <PageHeader title={m.regional_title()} />
      <Block className="max-w-md">
        <UnitField value={unit} onValueChange={setUnit} />
      </Block>
      <Block key={unit}>
        {unit ? (
          <RegionalHistory unit={unit} />
        ) : (
          <Card>
            <EmptyState
              icon={<MapPinIcon />}
              title={m.console_regional_pick()}
              description={m.console_regional_pick_next()}
            />
          </Card>
        )}
      </Block>
    </Page>
  );
}

function RegionalHistory({ unit }: { unit: string }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [adding, setAdding] = useState(false);
  const [open, setOpen] = useState<string>();
  const pages = usePages<RegionalCheck>(["regional", unit], (cursor) =>
    ok(listRegionalChecks(unit, { limit: 10, cursor }, readOptions)),
  );
  const picked = pages.items.find((check) => check.id === open);
  // Only the latest check decides; the ones before it are history.
  const state = (check: RegionalCheck) =>
    check.id === pages.items[0]?.id
      ? states[regionalStatus(check, today)]
      : { label: outcomes[check.outcome], tone: "neutral" as const };
  return (
    <>
      <RecordList<RegionalCheck>
        title={m.regional_history()}
        actions={
          <Button variant="primary" disabled={!!pages.error} onClick={() => setAdding(true)}>
            {m.regional_save()}
          </Button>
        }
        pages={pages}
        columns={[
          { label: m.regional_region(), main: true },
          { label: m.regional_checked(), width: "w-36", hide: "@2xl" },
          { label: m.regional_review(), width: "w-36", hide: "@xl" },
          { label: m.regional_outcome(), width: "w-44", strong: true },
        ]}
        row={(check) => ({
          key: check.id,
          onClick: () => setOpen(check.id),
          cells: [
            <TwoLine key="region" title={check.region} note={check.authority} />,
            formatDate(new Date(check.checkedOn)),
            formatDate(new Date(check.reviewBy)),
            <Badge key="state" tone={state(check).tone}>
              {state(check).label()}
            </Badge>,
          ],
        })}
        empty={{ title: m.regional_empty(), description: m.regional_scope() }}
      />
      {picked && (
        <DetailSheet
          title={picked.region}
          status={<Badge tone={state(picked).tone}>{state(picked).label()}</Badge>}
          onClose={() => setOpen(undefined)}
        >
          <FactGrid
            className="@lg:grid-cols-1"
            items={[
              { label: m.regional_authority(), value: picked.authority },
              { label: m.regional_checked(), value: formatDate(new Date(picked.checkedOn)) },
              { label: m.regional_review(), value: formatDate(new Date(picked.reviewBy)) },
              { label: m.regional_outcome(), value: outcomes[picked.outcome]() },
            ]}
          />
          <Section title={m.regional_sources()}>
            <p className="text-sm wrap-anywhere whitespace-pre-wrap">{picked.sources}</p>
          </Section>
        </DetailSheet>
      )}
      {adding && <RegionalForm unit={unit} today={today} onClose={() => setAdding(false)} />}
    </>
  );
}

function RegionalForm({
  unit,
  today,
  onClose,
}: {
  unit: string;
  today: string;
  onClose: () => void;
}) {
  const [checked, setChecked] = useState(today);
  const { nameOf } = useDirectory();
  return (
    <FormDialog
      title={m.regional_save()}
      description={m.regional_scope()}
      submit={m.regional_save()}
      saved={m.regional_saved()}
      onClose={onClose}
      confirm={(form) =>
        m.regional_confirm({
          unit: nameOf(unit),
          date: formatDate(new Date(checked)),
          outcome: outcomes[(text(form, "outcome") ?? "unresolved") as keyof typeof outcomes](),
          region: text(form, "region") ?? "",
        })
      }
      send={(form, key) => {
        const parsed = RecordRegionalCheckBody.safeParse({
          region: text(form, "region"),
          authority: text(form, "authority"),
          checkedOn: checked,
          reviewBy: text(form, "reviewBy"),
          sources: text(form, "sources"),
          outcome: text(form, "outcome"),
          scope: "school_held_voluntary_savings",
        });
        if (!parsed.success || parsed.data.reviewBy <= parsed.data.checkedOn)
          return Promise.reject(new Refusal(m.regional_invalid()));
        return recordRegionalCheck(unit, parsed.data, writeOptions(key));
      }}
    >
      {(errors) => (
        <>
          <Field label={m.regional_region()} error={errors.region}>
            <Input required name="region" minLength={2} maxLength={100} />
          </Field>
          <Field label={m.regional_authority()} error={errors.authority}>
            <Input required name="authority" maxLength={200} />
          </Field>
          <div className="grid items-start gap-4 sm:grid-cols-2">
            <Field label={m.regional_checked()} error={errors.checkedOn}>
              <DatePicker
                required
                name="checkedOn"
                value={checked}
                onChange={setChecked}
                today={today}
                max={today}
              />
            </Field>
            <Field label={m.regional_review()} error={errors.reviewBy}>
              <DatePicker required name="reviewBy" today={today} min={checked || undefined} />
            </Field>
          </div>
          <Field
            label={m.regional_sources()}
            hint={m.regional_source_hint()}
            error={errors.sources}
          >
            <Textarea required name="sources" minLength={20} maxLength={2000} rows={5} />
          </Field>
          <ChoiceField
            label={m.regional_outcome()}
            name="outcome"
            words={outcomes}
            error={errors.outcome}
          />
        </>
      )}
    </FormDialog>
  );
}
