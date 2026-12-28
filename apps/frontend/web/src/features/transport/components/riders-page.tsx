import type { FeeBillPreview } from "@cendekia/api-client/finance";
import type { RiderGroup } from "@cendekia/api-client/transport";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { BusIcon, FileTextIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage, FormError } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { Failure, FormDialog } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { PickUnit } from "~/components/states/pick-unit";
import { shortPlainDay } from "~/lib/day-text";

import { dispatch } from "../api/journeys";
import { billingRoster } from "../model/manifest";

const ridersKey = (unit: string) => ["transport", unit, "riders"] as const;

const icon = <BusIcon />;
function previewBox(bill: FeeBillPreview) {
  return (
    <>
      <p className="text-sm">
        {m.trs_due()} {shortPlainDay(bill.dueOn)}
      </p>
      <ul className="divide-y text-sm">
        {bill.rows.map((row) => (
          <li key={row.studentId} className="flex flex-wrap justify-between gap-2 py-2">
            <span className="min-w-0 wrap-anywhere">{row.studentDisplay ?? m.trs_unnamed()}</span>
            <span className="tabular-nums">
              {row.rowStatus === "eligible" && row.netAmount !== undefined
                ? formatRupiah(row.netAmount)
                : m.trs_excluded()}
            </span>
          </li>
        ))}
      </ul>
      <strong className="tabular-nums">
        {m.trs_total()} {formatRupiah(bill.totalNetAmount)}
      </strong>
      {(!bill.ready || bill.openRun) && (
        <p>{bill.openRun ? m.trs_continue() : m.trs_not_ready()}</p>
      )}
    </>
  );
}
function download(group: RiderGroup) {
  return (
    <ExportMenu
      subject={m.trs_riders()}
      table={() => ({
        header: [m.trs_name(), m.thf_pupil()],
        rows: group.pupils.map((p) => [group.label, p.name]),
      })}
    />
  );
}
function Billing({
  unit,
  group,
  remember,
}: {
  unit: string;
  group: RiderGroup;
  remember: (selection?: string) => void;
}) {
  const client = useQueryClient();
  const selection = billingRoster(group);
  const api = dispatch(unit);
  const plans = useQuery({
    queryKey: ["transport", unit, "plans"],
    queryFn: api.plans,
    select: (rows) => rows.filter((p) => p.kind === "activity"),
  });
  const [plan, pick] = useState("");
  const [bill, review] = useState<FeeBillPreview>();
  const [confirm, ask] = useState(false);
  const preview = useCommand({
    send: (key: string) => {
      if (!plan) throw new FormError(m.form_required());
      remember(selection);
      return api.preview(key, group, plan);
    },
    done: review,
  });
  return (
    <Card>
      <CardHeader title={m.trs_bill()} />
      <CardBody>
        <ListState query={plans} explain={errorMessage}>
          {(rows) =>
            !rows.length ? (
              <p className="text-sm">{m.trs_no_plan()}</p>
            ) : (
              <div className="grid gap-3">
                <Field label={m.trs_plan()}>
                  <SearchSelect
                    disabled={preview.busy}
                    value={plan}
                    onValueChange={(id) => {
                      preview.changed();
                      remember();
                      review(undefined);
                      pick(id);
                    }}
                    options={rows.map((p) => ({
                      value: p.id,
                      label: p.title,
                      hint: formatRupiah(p.amount),
                    }))}
                  />
                </Field>
                <Failure text={preview.failure} />
                {bill && previewBox(bill)}
                {bill?.ready && !bill.openRun ? (
                  <Button variant="primary" onClick={() => ask(true)}>
                    <FileTextIcon />
                    {m.trs_issue()}
                  </Button>
                ) : (
                  <Button
                    variant="primary"
                    loading={preview.busy}
                    onClick={() => preview.run(undefined)}
                  >
                    <FileTextIcon />
                    {m.trs_preview()}
                  </Button>
                )}
                {bill && confirm && (
                  <FormDialog
                    title={m.trs_issued()}
                    description={m.trs_confirm({
                      amount: formatRupiah(bill.totalNetAmount),
                      n: formatNumber(bill.totalEligibleCount),
                    })}
                    submit={m.trs_issue()}
                    onClose={() => ask(false)}
                    send={async (key) => {
                      const latest = await api.riders();
                      if (!latest.items.some((g) => billingRoster(g) === selection)) {
                        ask(false);
                        review(undefined);
                        client.setQueryData(ridersKey(unit), latest);
                        return null;
                      }
                      return api.issue(key, plan, bill);
                    }}
                    onSaved={(run) => {
                      if (!run) return;
                      toast.success(run.status === "completed" ? m.trs_sent() : m.trs_continue());
                      remember();
                      review(undefined);
                      ask(false);
                    }}
                  >
                    {() => null}
                  </FormDialog>
                )}
              </div>
            )
          }
        </ListState>
      </CardBody>
    </Card>
  );
}

function List({ unit, issue }: { unit: string; issue: boolean }) {
  const query = useQuery({
    queryKey: ridersKey(unit),
    queryFn: dispatch(unit).riders,
    gcTime: 0,
  });
  const [id, select] = useState("");
  const [checked, remember] = useState<string>();
  return (
    <Page>
      <PageHeader title={m.trs_riders()} />
      <Block>
        <ListState query={query} explain={errorMessage}>
          {({ items }) => {
            const group = items.find((g) => g.id === id) ?? items[0];
            const current = group && billingRoster(group);
            const stale = checked && current !== checked ? <Failure text={m.trs_stale()} /> : null;
            if (!group)
              return (
                <Card>
                  {stale}
                  <EmptyState title={m.trs_empty()} icon={icon} />
                </Card>
              );
            return (
              <div className="grid items-start gap-3 lg:grid-cols-2">
                <Card>
                  <CardHeader
                    title={m.trs_count({ n: formatNumber(group.pupils.length) })}
                    actions={download(group)}
                  />
                  <CardBody>
                    <Field label={m.trs_choose()}>
                      <SearchSelect
                        value={group.id}
                        onValueChange={(next) => {
                          remember(undefined);
                          select(next);
                        }}
                        options={items.map((g) => ({ value: g.id, label: g.label }))}
                      />
                    </Field>
                    {stale}
                    {!group.pupils.length && <p>{m.trs_no_riders()}</p>}
                    <ol className="mt-3 list-inside list-decimal divide-y text-sm">
                      {group.pupils.map((p) => (
                        <li key={p.id} className="py-2 wrap-anywhere">
                          {p.name}
                        </li>
                      ))}
                    </ol>
                  </CardBody>
                </Card>
                {issue && group.pupils.length > 0 && (
                  <Billing key={current} unit={unit} group={group} remember={remember} />
                )}
              </div>
            );
          }}
        </ListState>
      </Block>
    </Page>
  );
}

export function RidersPage({ unit, issue }: { unit: string | null; issue: boolean }) {
  return unit ? <List key={unit} unit={unit} issue={issue} /> : <PickUnit title={m.trs_riders()} />;
}
