import type { GatewayReportResult, GatewaySettlement } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { DialogBody, DialogFooter } from "@cendekia/ui/components/dialog";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { FormFrame } from "@cendekia/ui/components/form-frame";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { FileMagnifyingGlassIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { toast } from "sonner";

import { allPages } from "~/api/all-pages";
import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { useBusinessDay } from "~/hooks/use-business-day";
import { useCashWrite } from "~/hooks/use-cash-write";
import { shortPlainDay } from "~/lib/day-text";

import { checkReport, settlements } from "../hooks/fees-api";
import { useListView, useRefresh } from "./fee-list";
import { settlementStates } from "./gateway-labels";
import { PaymentWriteState, usePaymentConnection } from "./payment-write-state";

// Unverified provider exceptions carry no accepted amount, even if the raw report named one.
const hasDeposit = (s: GatewaySettlement) =>
  s.status === "matched" || s.status === "waiting" || (s.status === "bank" && !!s.lineId);

export async function settlementTable(unit: string) {
  const items = await allPages((cursor) => settlements(unit, cursor));
  return {
    header: [
      m.fee_online_payout_date(),
      m.fee_online_payout_id(),
      m.fee_online_line_id(),
      m.fee_status(),
      m.fee_online_gross(),
      m.fee_online_cost(),
      m.fee_online_withheld(),
      m.fee_online_net(),
    ],
    rows: items.map((s) => [
      shortPlainDay(s.date),
      s.providerId,
      s.lineId ?? "",
      settlementStates[s.status].label(),
      hasDeposit(s) ? s.gross : "",
      hasDeposit(s) ? s.cost : "",
      hasDeposit(s) ? s.withheld : "",
      hasDeposit(s) ? s.net : "",
    ]),
    text: [0, 1, 2, 3],
  };
}

export function ReportForm({
  unit,
  onClose,
  initialDay,
}: {
  unit: string;
  onClose: () => void;
  initialDay?: string;
}) {
  const [chosen, choose] = useState<string>();
  const today = useBusinessDay(unit).data?.today;
  const day = chosen ?? initialDay ?? today ?? "";
  const { check, clear, errors } = useFormCheck();
  const online = usePaymentConnection();
  const refresh = useRefresh(unit);
  const write = useCashWrite<GatewayReportResult>(unit, (result) => {
    if (result.exceptions) toast.warning(m.fee_online_report_warning({ count: result.exceptions }));
    else
      toast.success(
        m.fee_online_report_result({ settlements: result.settlements, refunds: result.refunds }),
      );
    refresh();
    onClose();
  });
  return (
    <FormFrame
      surface="dialog"
      title={m.fee_online_report()}
      busy={write.busy}
      touched={chosen !== undefined}
      onClose={onClose}
    >
      <form
        noValidate
        className="contents"
        onSubmit={(e) => {
          e.preventDefault();
          if (!online) return;
          if (check(e.currentTarget) && day) write.send((headers) => checkReport(day, headers));
        }}
      >
        <DialogBody>
          <Field
            label={m.fee_online_payout_date()}
            hint={m.fee_online_report_hint()}
            error={errors.day}
          >
            <DatePicker
              required
              name="day"
              max={today}
              value={day}
              disabled={write.busy}
              onChange={(v) => {
                clear();
                choose(v);
              }}
            />
          </Field>
          <PaymentWriteState online={online} write={write} />
        </DialogBody>
        <DialogFooter>
          <Button type="button" variant="ghost" disabled={write.busy} onClick={onClose}>
            {m.period_cancel()}
          </Button>
          {!write.retry && (
            <Button type="submit" disabled={!online} variant="primary" loading={write.busy}>
              <FileMagnifyingGlassIcon aria-hidden />
              {m.fee_online_report()}
            </Button>
          )}
        </DialogFooter>
      </form>
    </FormFrame>
  );
}

function Deposit({ item: s, importBank }: { item: GatewaySettlement; importBank: boolean }) {
  const state = settlementStates[s.status];
  const matched = s.status === "matched";
  const waiting = s.status === "waiting";
  return (
    <li className="grid min-w-0 gap-3 p-4 text-sm wrap-anywhere @2xl:grid-cols-2 @2xl:gap-8">
      <div className="flex min-w-0 flex-col items-start gap-1.5">
        <span className="text-muted-foreground">{shortPlainDay(s.date)}</span>
        {hasDeposit(s) && (
          <div className="flex flex-wrap items-baseline gap-x-2">
            <strong className="text-xl tabular-nums">{formatRupiah(s.net)}</strong>
            <span className="text-muted-foreground">
              {matched ? m.fee_online_net() : m.fee_online_expected()}
            </span>
          </div>
        )}
        <Badge tone={matched ? "success" : waiting ? "warning" : "danger"}>{state.label()}</Badge>
        {"help" in state && (!waiting || importBank) && <p>{state.help()}</p>}
        {waiting && importBank && (
          <Button asChild variant="secondary">
            <Link to="/billing/bank-statements" search={true}>
              {m.fee_online_open_bank()}
            </Link>
          </Button>
        )}
      </div>
      <div className="min-w-0">
        {hasDeposit(s) && (
          <Facts
            className="rounded-xl bg-subtle px-3"
            items={[
              { label: m.fee_online_gross(), value: formatRupiah(s.gross) },
              { label: m.fee_online_cost(), value: formatRupiah(-s.cost) },
              { label: m.fee_online_withheld(), value: formatRupiah(-s.withheld) },
            ]}
          />
        )}
        <details className="text-muted-foreground">
          <summary className="cursor-pointer py-2 text-foreground pointer-coarse:py-3">
            {m.fee_online_payout_id()}
          </summary>
          <p className="select-all">{s.providerId}</p>
          {s.lineId && (
            <>
              <p className="mt-2">{m.fee_online_line_id()}</p>
              <p className="select-all">{s.lineId}</p>
            </>
          )}
        </details>
      </div>
    </li>
  );
}

export function SettlementsPanel({
  unit,
  check,
  importBank,
}: {
  unit: string;
  check: boolean;
  importBank: boolean;
}) {
  const [open, setOpen] = useState(false);
  const list = useListView("all");
  const query = useQuery({
    queryKey: ["fees", unit, "payouts", list.cursor],
    queryFn: () => settlements(unit, list.cursor),
    gcTime: 0,
  });
  const next = query.data?.nextCursor;
  return (
    <>
      <Card className="@container">
        {check && (
          <div className="flex justify-end border-b p-3">
            <Button variant="primary" onClick={() => setOpen(true)}>
              <FileMagnifyingGlassIcon aria-hidden />
              {m.fee_online_report()}
            </Button>
          </div>
        )}
        <ListState query={query} explain={errorMessage}>
          {(page) =>
            page.items.length === 0 ? (
              <EmptyState title={m.fee_online_payout_empty()} />
            ) : (
              <ul className="divide-y">
                {page.items.map((item) => (
                  <Deposit key={item.id} item={item} importBank={importBank} />
                ))}
              </ul>
            )
          }
        </ListState>
        <Pager previous={list.previous} next={next ? () => list.next(next) : undefined} />
      </Card>
      {open && (
        <ReportForm
          unit={unit}
          onClose={() => {
            setOpen(false);
            list.restart();
          }}
        />
      )}
    </>
  );
}
