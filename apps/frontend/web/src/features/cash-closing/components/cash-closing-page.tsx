import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { Textarea } from "@cendekia/ui/components/textarea";
import { ReviewList, Wizard } from "@cendekia/ui/components/wizard";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { KpiStrip } from "~/components/common/kpi-strip";
import { Money } from "~/components/dashboard/money";
import { ExportMenu } from "~/components/data-transfer/export-menu";

import { useCashClosing } from "../hooks/use-cash-closing";
import {
  buildClosingExportTable,
  canProceedClosingStep,
  computeCountedTotal,
  computeDifference,
  computeExpectedTotal,
  formatSignedRupiah,
  initialCounts,
  zeroCounts,
} from "../model/cash-closing-model";
import type { CashClosingSnapshot } from "../model/cash-closing-repository";
import { CashClosingState } from "./cash-closing-state";
import { ClosingCountStep } from "./closing-count-step";
import { DesksStep, EnvelopesStep } from "./closing-tables";
import { LiveClosing } from "./live-closing";

export interface CashClosingPageProps {
  canCount?: boolean;
  canLock?: boolean;
  canDemoWrite?: boolean;
  readHandovers?: boolean;
}

export function CashClosingPage({
  canCount = false,
  canLock = false,
  canDemoWrite = false,
  readHandovers = false,
}: CashClosingPageProps = {}) {
  const { unit, query } = useCashClosing();
  const isDemo = import.meta.env.VITE_API_MOCK === "true";
  const allowCount = canCount || (isDemo && canDemoWrite);
  const allowLock = canLock || (isDemo && canDemoWrite);

  if (!isDemo && unit)
    return (
      <LiveClosing
        readHandovers={readHandovers}
        key={unit}
        unit={unit}
        canCount={canCount}
        canLock={canLock}
      />
    );
  if (!query.data) {
    return <CashClosingState title={m.nav_day_close()} query={query} />;
  }

  return (
    <CashClosingWorkspace
      key={unit ?? "default"}
      snapshot={query.data}
      readHandovers={readHandovers}
      canCount={allowCount}
      canLock={allowLock}
    />
  );
}

function closingSteps() {
  return [
    { key: "desk", label: m.closing_step_desk() },
    { key: "envelopes", label: m.closing_step_envelopes() },
    { key: "count", label: m.closing_step_count() },
    { key: "diff", label: m.closing_step_diff() },
    { key: "close", label: m.closing_step_close() },
  ];
}

interface WorkspaceProps {
  readHandovers: boolean;
  snapshot: CashClosingSnapshot;
  canCount: boolean;
  canLock: boolean;
}

function CashClosingWorkspace({ snapshot, canCount, canLock, readHandovers }: WorkspaceProps) {
  const [step, setStep] = useState(0);
  const [counts, setCounts] = useState(() => initialCounts(snapshot.denominations));
  const [countSaved, setCountSaved] = useState(snapshot.locked);
  const [note, setNote] = useState("");
  const [locked, setLocked] = useState(snapshot.locked);

  const steps = closingSteps();
  const expected = computeExpectedTotal(snapshot.openingBalance, snapshot.movements);
  const counted = computeCountedTotal(snapshot.denominations, counts);
  const diff = computeDifference(counted, expected);
  const revealed = countSaved || locked;
  const canNext = canProceedClosingStep({
    step,
    countSaved,
    difference: diff,
    note,
    locked,
    canLock,
  });

  function handleLock() {
    if (!canLock || locked) return;
    setLocked(true);
    toast.success(m.closing_locked_toast(), {
      description: m.closing_locked_toast_desc({ date: snapshot.nextPostingDateLabel }),
    });
  }

  const exportAction = useMemo(
    () => (
      <ExportMenu
        subject={m.closing_report_subject()}
        label={m.closing_report_label()}
        kind="document"
        table={() => buildClosingExportTable(snapshot, counts, note, locked)}
      />
    ),
    [snapshot, counts, note, locked],
  );
  const statusChip = locked
    ? m.closing_locked_chip()
    : m.closing_deadline_chip({ time: snapshot.deadlineTime });

  return (
    <Page>
      <PageHeader
        title={m.nav_day_close()}
        meta={[snapshot.businessDateLabel, statusChip]}
        actions={exportAction}
      />

      {locked && (
        <Block>
          <Notice
            tone="success"
            title={m.closing_locked_banner({ date: snapshot.nextPostingDateLabel })}
          />
        </Block>
      )}

      <Block>
        <ClosingSummaryStrip
          expected={expected}
          counted={counted}
          diff={diff}
          revealed={revealed}
          completedSteps={locked ? steps.length : step}
          totalSteps={steps.length}
        />
      </Block>

      <Block>
        <Card sheetClassName="p-5">
          <Wizard
            steps={steps}
            current={step}
            onStep={setStep}
            canNext={canNext}
            finishLabel={locked ? m.closing_finish_locked() : m.closing_finish_lock()}
            onFinish={handleLock}
          >
            {step === 0 && <DesksStep desks={snapshot.desks} />}
            {step === 1 && (
              <EnvelopesStep readHandovers={readHandovers} envelopes={snapshot.envelopes} />
            )}
            {step === 2 && (
              <ClosingCountStep
                denominations={snapshot.denominations}
                counts={counts}
                counted={counted}
                openingBalance={snapshot.openingBalance}
                movements={snapshot.movements}
                expected={expected}
                difference={diff}
                countSaved={countSaved}
                locked={locked}
                canCount={canCount}
                onChangeCount={(value, next) => setCounts((prev) => ({ ...prev, [value]: next }))}
                onClearCounts={() => setCounts(zeroCounts(snapshot.denominations))}
                onSaveCount={() => setCountSaved(true)}
              />
            )}
            {step === 3 && (
              <DifferenceStep
                expected={expected}
                counted={counted}
                diff={diff}
                note={note}
                disabled={locked || !canCount}
                onChangeNote={setNote}
              />
            )}
            {step === 4 && (
              <FinalReviewStep snapshot={snapshot} counted={counted} diff={diff} note={note} />
            )}
          </Wizard>
        </Card>
      </Block>
    </Page>
  );
}

function ClosingSummaryStrip({
  expected,
  counted,
  diff,
  revealed,
  completedSteps,
  totalSteps,
}: {
  expected: number;
  counted: number;
  diff: number;
  revealed: boolean;
  completedSteps: number;
  totalSteps: number;
}) {
  const diffFoot = !revealed
    ? m.closing_kpi_book_hidden()
    : diff === 0
      ? m.closing_kpi_diff_match()
      : diff < 0
        ? m.closing_kpi_diff_short()
        : m.closing_kpi_diff_over();

  const hidden = <span className="text-2xl font-semibold">—</span>;
  const items = [
    {
      label: m.closing_kpi_book(),
      value: revealed ? <Money value={expected} size="lg" /> : hidden,
      foot: revealed ? m.closing_kpi_book_foot() : m.closing_kpi_book_hidden(),
    },
    {
      label: m.closing_kpi_counted(),
      value: <Money value={counted} size="lg" />,
      foot: m.closing_kpi_counted_foot(),
    },
    {
      label: m.closing_kpi_diff(),
      value: revealed ? (
        <span className={diff !== 0 ? "text-warning-ink" : undefined}>
          <Money value={Math.abs(diff)} size="lg" />
        </span>
      ) : (
        hidden
      ),
      foot: diffFoot,
    },
    {
      label: m.closing_kpi_steps(),
      value: (
        <span className="text-2xl font-semibold tabular">
          {completedSteps} / {totalSteps}
        </span>
      ),
      foot: (
        <Progress value={(completedSteps / totalSteps) * 100} aria-label={m.closing_kpi_steps()} />
      ),
    },
  ];
  return (
    <KpiStrip
      items={items.map((item) => ({
        label: item.label,
        value: item.value,
        foot: <div className="truncate text-xs text-muted-foreground">{item.foot}</div>,
      }))}
      className="[&_[data-slot=card]]:min-w-0"
    />
  );
}
function DifferenceStep({
  expected,
  counted,
  diff,
  note,
  disabled,
  onChangeNote,
}: {
  expected: number;
  counted: number;
  diff: number;
  note: string;
  disabled: boolean;
  onChangeNote: (value: string) => void;
}) {
  return (
    <div className="flex max-w-xl flex-col gap-4">
      <ReviewList
        items={[
          { label: m.closing_recon_expected(), value: <Money value={expected} /> },
          { label: m.closing_recon_counted(), value: <Money value={counted} /> },
          {
            label: m.closing_kpi_diff(),
            value: (
              <span className={diff !== 0 ? "text-warning-ink" : ""}>
                {diff !== 0 ? formatSignedRupiah(diff) : formatRupiah(diff)}
              </span>
            ),
          },
        ]}
      />
      {diff !== 0 && (
        <Field label={m.closing_diff_note_label()} hint={m.closing_diff_note_hint()}>
          <Textarea
            rows={3}
            disabled={disabled}
            value={note}
            onChange={(e) => onChangeNote(e.target.value)}
            placeholder={m.closing_diff_note_placeholder()}
          />
        </Field>
      )}
    </div>
  );
}

function FinalReviewStep({
  snapshot,
  counted,
  diff,
  note,
}: {
  snapshot: CashClosingSnapshot;
  counted: number;
  diff: number;
  note: string;
}) {
  const matchedDesks = snapshot.desks.filter((d) => d.recordedAmount === d.handedAmount).length;
  const postedEnvelopes = snapshot.envelopes.filter((e) => e.status === "posted").length;
  const items = [
    {
      label: m.closing_review_desks(),
      value: m.closing_review_desks_match({ count: matchedDesks }),
    },
    {
      label: m.closing_review_envelopes(),
      value: m.closing_review_envelopes_of({
        posted: postedEnvelopes,
        total: snapshot.envelopes.length,
      }),
    },
    { label: m.closing_review_safe(), value: <Money value={counted} /> },
    {
      label: m.closing_kpi_diff(),
      value: diff !== 0 ? formatSignedRupiah(diff) : m.closing_review_diff_none(),
    },
    ...(note.trim() ? [{ label: m.closing_review_note(), value: note.trim() }] : []),
  ];
  return (
    <div className="max-w-xl">
      <ReviewList items={items} />
    </div>
  );
}
