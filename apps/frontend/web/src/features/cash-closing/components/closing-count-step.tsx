import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { SegmentBar } from "@cendekia/ui/charts/segment-bar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { CardHeader, CardTitle } from "@cendekia/ui/components/card";
import { NumberStepper } from "@cendekia/ui/components/number-stepper";
import { cn } from "@cendekia/ui/lib/utils";
import { BanknotesIcon, LockClosedIcon, ScaleIcon } from "@heroicons/react/24/outline";
import { AnimatePresence, useReducedMotion } from "motion/react";
import * as motion from "motion/react-m";

import { formatSignedRupiah, type DenominationCounts } from "../model/cash-closing-model";
import type { CashMovementLine, DenominationSpec } from "../model/cash-closing-repository";

const DENOM_COLOR: Record<number, string> = {
  100_000: "bg-primary",
  50_000: "bg-chart-2",
  20_000: "bg-chart-3",
  10_000: "bg-chart-4",
  5_000: "bg-border-strong",
  2_000: "bg-border-strong",
  1_000: "bg-border-strong",
  500: "bg-muted-foreground/40",
  200: "bg-muted-foreground/40",
  100: "bg-muted-foreground/40",
};

interface ClosingCountStepProps {
  denominations: readonly DenominationSpec[];
  counts: DenominationCounts;
  counted: number;
  openingBalance: number;
  movements: readonly CashMovementLine[];
  expected: number;
  difference: number;
  countSaved: boolean;
  locked: boolean;
  canCount: boolean;
  onChangeCount: (value: number, next: number) => void;
  onClearCounts: () => void;
  onSaveCount: () => void;
}

export function ClosingCountStep(props: ClosingCountStepProps) {
  const {
    denominations,
    counts,
    counted,
    openingBalance,
    movements,
    expected,
    difference,
    countSaved,
    locked,
    canCount,
    onChangeCount,
    onClearCounts,
    onSaveCount,
  } = props;
  const disabled = locked || !canCount;

  return (
    <div className="grid gap-4 @5xl:grid-cols-12">
      <section className="flex flex-col rounded-lg bg-subtle @5xl:col-span-8">
        <CardHeader>
          <CardTitle>
            <h2 className="flex items-center gap-2 text-base font-medium">
              <BanknotesIcon className="size-5 shrink-0" aria-hidden />
              {m.closing_count_title()}
            </h2>
          </CardTitle>
          {!disabled && (
            <Button size="sm" variant="ghost" onClick={onClearCounts}>
              {m.closing_count_clear()}
            </Button>
          )}
        </CardHeader>
        <div className="px-4 pt-2">
          <SegmentBar
            size="md"
            segments={denominations.map((d) => ({
              key: String(d.value),
              value: d.value * (counts[d.value] ?? 0),
              className: DENOM_COLOR[d.value] ?? "bg-border-strong",
            }))}
          />
        </div>
        <ul className="mt-2 flex flex-col p-2">
          {denominations.map((d) => {
            const qty = counts[d.value] ?? 0;
            const label =
              d.form === "coin"
                ? m.closing_count_label_coin({ value: formatRupiah(d.value) })
                : m.closing_count_label_note({ value: formatRupiah(d.value) });
            const unit =
              d.form === "coin" ? m.closing_count_unit_coin() : m.closing_count_unit_note();
            return (
              <li
                key={`${d.form}-${d.value}`}
                className="flex flex-wrap items-center gap-x-3 gap-y-1.5 rounded-lg px-2 py-2 hover:bg-card/60"
              >
                <span
                  aria-hidden
                  className={cn(
                    "shadow-tile relative shrink-0 overflow-hidden",
                    d.form === "coin" ? "size-6 rounded-full" : "h-6 w-10 rounded-chip",
                    DENOM_COLOR[d.value] ?? "bg-border-strong",
                  )}
                >
                  <span className="absolute inset-y-1 right-1 w-2 rounded-full bg-white/30" />
                </span>
                <span className="w-24 text-sm font-medium tabular">{formatRupiah(d.value)}</span>
                <NumberStepper
                  label={label}
                  disabled={disabled}
                  value={qty}
                  max={100_000}
                  onValueChange={(next) => onChangeCount(d.value, next)}
                />
                <span className="text-xs text-faint-foreground">{unit}</span>
                <span className="ml-auto text-sm font-medium tabular">
                  {formatRupiah(d.value * qty)}
                </span>
              </li>
            );
          })}
        </ul>
        <div className="mt-auto flex flex-wrap items-center justify-between gap-3 border-t px-4 py-3">
          <div>
            <span className="block text-xs text-muted-foreground">{m.closing_count_total()}</span>
            <span className="text-xl font-semibold tracking-tight tabular">
              {formatRupiah(counted)}
            </span>
          </div>
          {!disabled && (
            <Button variant="primary" onClick={onSaveCount}>
              {countSaved ? m.closing_count_recount() : m.closing_count_save()}
            </Button>
          )}
        </div>
      </section>

      <ReconciliationPanel
        openingBalance={openingBalance}
        movements={movements}
        expected={expected}
        counted={counted}
        difference={difference}
        revealed={countSaved || locked}
        locked={locked}
      />
    </div>
  );
}

function ReconciliationPanel({
  openingBalance,
  movements,
  expected,
  counted,
  difference,
  revealed,
  locked,
}: {
  openingBalance: number;
  movements: readonly CashMovementLine[];
  expected: number;
  counted: number;
  difference: number;
  revealed: boolean;
  locked: boolean;
}) {
  const reduced = useReducedMotion();

  return (
    <section className="flex flex-col rounded-lg bg-subtle @5xl:col-span-4" aria-live="polite">
      <CardHeader>
        <CardTitle>
          <h2 className="flex items-center gap-2 text-base font-medium">
            <ScaleIcon className="size-5 shrink-0" aria-hidden />
            {m.closing_recon_title()}
          </h2>
        </CardTitle>
      </CardHeader>
      {!revealed ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-2 p-6 text-center">
          <LockClosedIcon className="size-6 text-muted-foreground" aria-hidden />
          <p className="text-sm font-medium">{m.closing_recon_blind_title()}</p>
          <p className="text-xs text-muted-foreground">{m.closing_recon_blind_hint()}</p>
        </div>
      ) : (
        <>
          <dl className="flex flex-col gap-2.5 px-4 pt-2 text-sm">
            <div className="flex items-center justify-between gap-2">
              <dt className="text-muted-foreground">{m.closing_recon_opening()}</dt>
              <dd className="tabular">{formatRupiah(openingBalance)}</dd>
            </div>
            {movements.map((line) => (
              <div key={line.key} className="flex items-center justify-between gap-2">
                <dt className="text-muted-foreground">{line.label}</dt>
                <dd className={cn("tabular", line.amount < 0 && "text-muted-foreground")}>
                  {line.amount > 0 ? formatSignedRupiah(line.amount) : formatRupiah(line.amount)}
                </dd>
              </div>
            ))}
            <div className="flex items-center justify-between gap-2 border-t pt-2.5 font-medium">
              <dt>{m.closing_recon_expected()}</dt>
              <dd className="tabular">{formatRupiah(expected)}</dd>
            </div>
            <div className="flex items-center justify-between gap-2 font-medium">
              <dt>{m.closing_recon_counted()}</dt>
              <dd className="tabular">{formatRupiah(counted)}</dd>
            </div>
          </dl>
          <div className="p-4">
            <AnimatePresence mode="wait">
              <motion.div
                key={difference === 0 ? "ok" : "off"}
                initial={reduced ? false : { opacity: 0, scale: 0.98 }}
                animate={{ opacity: 1, scale: 1 }}
                exit={reduced ? undefined : { opacity: 0 }}
                transition={{ duration: reduced ? 0 : 0.2 }}
                className="flex flex-col items-center gap-1.5 rounded-lg bg-card px-4 py-5 text-center"
              >
                {difference === 0 ? (
                  <Badge tone="success">{m.closing_status_match()}</Badge>
                ) : (
                  <Badge tone="warning">{m.closing_status_pending()}</Badge>
                )}
                <div
                  className={cn(
                    "text-2xl font-semibold tracking-tight tabular",
                    difference !== 0 && "text-warning-ink",
                  )}
                >
                  {difference === 0 ? formatRupiah(counted) : formatSignedRupiah(difference)}
                </div>
                <p className="text-xs text-muted-foreground">
                  {difference === 0
                    ? locked
                      ? m.closing_recon_locked_ready()
                      : m.closing_recon_ready()
                    : difference < 0
                      ? m.closing_recon_short_hint({ amount: formatNumber(-difference) })
                      : m.closing_recon_over_hint()}
                </p>
              </motion.div>
            </AnimatePresence>
          </div>
        </>
      )}
    </section>
  );
}
