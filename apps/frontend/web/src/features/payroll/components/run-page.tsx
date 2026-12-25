import type { PayRun, PaySlip } from "@cendekia/api-client/payroll";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import {
  ArrowsClockwiseIcon,
  CheckIcon,
  HandCoinsIcon,
  PaperPlaneTiltIcon,
  PrinterIcon,
  ReceiptIcon,
  ShieldCheckIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { KpiStrip } from "~/components/common/kpi-strip";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";

import { keys, payApi } from "../hooks/pay-api";
import { matching, moved, payTable, takenOff } from "../model/run";
import { change, monthName, stateLabel, stateTone } from "../model/words";
import { JournalCard } from "./journal-card";
import { PrintSlips } from "./payslip-paper";
import { RunDialog, type RunStep } from "./run-dialogs";
import { SlipForm } from "./slip-form";
import { SlipSheet } from "./slip-sheet";

export type RunAccess = { prepare: boolean; approve: boolean };
type Props = { unit: string; can: RunAccess; onBack: () => void };

/** The pay of one month: what everybody gets, what changed, and the next step. */
export function RunPage({ id, ...props }: Props & { id: string }) {
  const { unit, onBack } = props;
  const query = useQuery({
    queryKey: keys.run(unit, id),
    queryFn: () => payApi.run(unit, id),
    // Everybody's pay leaves memory with the screen.
    gcTime: 0,
  });
  if (query.data)
    return <Opened run={query.data} {...props} onReload={() => void query.refetch()} />;
  return (
    <LoadingPage query={query} title={m.pay_runs_title()} back={m.pay_back()} onBack={onBack} />
  );
}

type Asking = { step: RunStep } | { slip: PaySlip; edit?: true };

function Opened({
  run,
  unit,
  can,
  onBack,
  onReload,
}: Props & { run: PayRun; onReload: () => void }) {
  const client = useQueryClient();
  const [asking, ask] = useState<Asking>();
  const [printing, print] = useState<readonly PaySlip[]>();
  const close = () => ask(undefined);
  const done = (next: PayRun, message: string) => {
    client.setQueryData(keys.run(unit, run.id), next);
    void client.invalidateQueries({ queryKey: keys.runs(unit) });
    close();
    toast.success(message);
  };
  const cancel = () => {
    // A refused step may mean that somebody else took one.
    close();
    onReload();
  };
  const editable = can.prepare && run.state === "draft";
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.pay_back()} onBack={onBack}>
            {m.pay_run_title({ month: monthName(run.month) })}
          </BackTitle>
        }
        meta={[
          <Badge key="state" tone={stateTone[run.state]}>
            {stateLabel[run.state]()}
          </Badge>,
        ]}
        actions={<Steps run={run} can={can} onStep={(step) => ask({ step })} />}
      />
      <Notices run={run} approver={can.approve} />
      <KpiStrip
        items={[
          {
            label: m.pay_net(),
            value: <Figure value={run.net} />,
            icon: netIcon,
            foot: <People run={run} />,
          },
          { label: m.pay_tax(), value: <Figure value={run.tax} />, icon: taxIcon },
          { label: m.pay_bpjs(), value: <Figure value={run.contributions} />, icon: bpjsIcon },
        ]}
      />
      <Slips run={run} onOpen={(slip) => ask({ slip })} onPrint={() => print(run.slips)} />
      <Block>
        <JournalCard journal={run.journal} />
      </Block>
      {asking && "step" in asking && (
        <RunDialog {...{ unit, run }} step={asking.step} onDone={done} onClose={cancel} />
      )}
      {asking && "slip" in asking && !asking.edit && (
        <SlipSheet
          slip={asking.slip}
          {...(editable ? { onEdit: () => ask({ ...asking, edit: true }) } : {})}
          onPrint={() => {
            close();
            print([asking.slip]);
          }}
          onClose={close}
        />
      )}
      {asking && "slip" in asking && asking.edit && (
        <EditSlip
          {...{ unit, run, slip: asking.slip }}
          onSaved={(next) => done(next, m.pay_slip_saved())}
          onClose={cancel}
        />
      )}
      {printing && (
        <PrintSlips
          unit={unit}
          slips={printing.map((slip) => ({
            slip,
            name: slip.name,
            month: run.month,
            ...(run.paidOn ? { paidOn: run.paidOn } : {}),
          }))}
          onDone={() => print(undefined)}
        />
      )}
    </Page>
  );
}

const netIcon = <HandCoinsIcon />;
const taxIcon = <ReceiptIcon />;
const bpjsIcon = <ShieldCheckIcon />;
const Figure = ({ value }: { value: number }) => (
  <span className="text-lg font-semibold whitespace-nowrap tabular">{formatRupiah(value)}</span>
);
const People = ({ run }: { run: PayRun }) => (
  <span className="text-xs text-muted-foreground">
    {m.pay_people({ count: formatNumber(run.people) })}
  </span>
);

function EditSlip({ unit, ...props }: Omit<Parameters<typeof SlipForm>[0], "components">) {
  const components = useQuery({
    queryKey: keys.components(unit),
    queryFn: () => payApi.components(unit),
  });
  return <SlipForm unit={unit} components={components.data?.items ?? []} {...props} />;
}

/** What the reader can do with the month now, the main step last. */
function Steps({
  run,
  can,
  onStep,
}: {
  run: PayRun;
  can: RunAccess;
  onStep: (step: RunStep) => void;
}) {
  if (can.prepare && run.state === "draft")
    return (
      <>
        <Button onClick={() => onStep("rebuild")}>
          <ArrowsClockwiseIcon aria-hidden />
          {m.pay_rebuild()}
        </Button>
        <Button
          variant="primary"
          disabled={run.slips.length === 0}
          onClick={() => onStep("submit")}
        >
          <PaperPlaneTiltIcon aria-hidden />
          {m.pay_submit()}
        </Button>
      </>
    );
  if (can.approve && !run.ownRun && run.state === "submitted")
    return (
      <>
        <Button onClick={() => onStep("return")}>{m.pay_return()}</Button>
        <Button variant="primary" onClick={() => onStep("approve")}>
          <CheckIcon aria-hidden />
          {m.pay_approve()}
        </Button>
      </>
    );
  if (run.state !== "approved") return null;
  return (
    <>
      {can.approve && !run.ownRun && !run.followed && (
        <Button onClick={() => onStep("void")}>{m.pay_void()}</Button>
      )}
      {can.prepare && (
        <Button variant="primary" onClick={() => onStep("pay")}>
          <HandCoinsIcon aria-hidden />
          {m.pay_pay()}
        </Button>
      )}
    </>
  );
}

function Notices({ run, approver }: { run: PayRun; approver: boolean }) {
  const below = run.slips.filter(({ net }) => net < 0).map(({ name }) => name);
  return (
    <>
      {run.note && (
        <Notice
          tone="warning"
          title={run.state === "void" ? m.pay_was_voided() : m.pay_was_returned()}
        >
          {run.note}
        </Notice>
      )}
      {approver && run.ownRun && run.state === "submitted" && (
        <Notice title={m.pay_other_approver()} />
      )}
      {below.length > 0 && (
        <Notice tone="warning" title={m.pay_below_zero()}>
          {below.join(", ")}
        </Notice>
      )}
      {run.missing.length > 0 && (
        <Notice tone="warning" title={m.pay_missing({ count: run.missing.length })}>
          {run.missing.map(({ name }) => name).join(", ")}
        </Notice>
      )}
    </>
  );
}

function Slips({
  run,
  onOpen,
  onPrint,
}: {
  run: PayRun;
  onOpen: (slip: PaySlip) => void;
  onPrint: () => void;
}) {
  const [search, type] = useState("");
  const slips = matching(run.slips, search);
  return (
    <Block>
      <Card>
        <Toolbar
          inset
          className="border-b"
          search={search}
          onSearch={type}
          placeholder={m.pay_search()}
          actions={
            run.slips.length > 0 && (
              <>
                <Button onClick={onPrint}>
                  <PrinterIcon aria-hidden />
                  {m.pay_print_all()}
                </Button>
                <ExportMenu
                  subject={m.pay_run_subject({ month: monthName(run.month) })}
                  table={() => payTable(run)}
                />
              </>
            )
          }
        />
        {slips.length === 0 ? (
          <EmptyState
            title={run.slips.length > 0 ? m.pay_no_match() : m.pay_no_slips()}
            description={run.slips.length > 0 ? undefined : m.pay_no_slips_hint()}
          />
        ) : (
          <DataList
            columns={[
              { label: m.pay_name(), main: true },
              { label: m.pay_earnings(), width: "w-36", align: "right", hide: "@2xl" },
              { label: m.pay_taken_off(), width: "w-32", align: "right", hide: "@2xl" },
              { label: m.pay_change(), width: "w-32", align: "right", hide: "@lg" },
              { label: m.pay_net(), width: "w-32", align: "right", strong: true },
            ]}
            rows={slips.map((slip) => ({
              key: slip.staffId,
              ...(slip.net < 0 ? { tone: "danger" as const } : {}),
              onClick: () => onOpen(slip),
              cells: [
                slip.name,
                formatRupiah(slip.earnings),
                formatRupiah(takenOff(slip)),
                <Moved key="moved" slip={slip} />,
                formatRupiah(slip.net),
              ],
            }))}
          />
        )}
      </Card>
    </Block>
  );
}

function Moved({ slip }: { slip: PaySlip }) {
  const by = moved(slip);
  return by === undefined ? <Badge>{m.pay_new()}</Badge> : change(by);
}
