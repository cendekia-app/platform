import type { BusinessDay, DayCloseStream } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { cn } from "@cendekia/ui/lib/utils";

import { cashDifference } from "~/lib/cash-difference";

export type SafeStream = BusinessDay["safeStreams"][number];
export type StreamAmounts = Partial<Record<SafeStream, number>>;

const names: Record<SafeStream, () => string> = {
  fees: m.fee_stream_fees,
  contributions: m.fee_stream_contributions,
};

/** One amount for each kind of money that shares the safe with savings. */
export function StreamFields({
  streams,
  amounts,
  onChange,
}: {
  streams: SafeStream[];
  amounts: StreamAmounts;
  onChange: (amounts: StreamAmounts) => void;
}) {
  return (
    <div className="grid gap-3 border-t pt-4">
      <div>
        <h3 className="text-sm font-semibold text-foreground">{m.closing_streams_title()}</h3>
        <p className="text-sm text-muted-foreground">{m.closing_streams_hint()}</p>
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        {streams.map((stream) => (
          <Field key={stream} label={names[stream]()}>
            <RupiahInput
              name={stream}
              value={amounts[stream] ?? 0}
              onValueChange={(amount) => onChange({ ...amounts, [stream]: amount })}
            />
          </Field>
        ))}
      </div>
    </div>
  );
}

/** What the books expect of each stream beside what was counted. */
export function StreamResults({ streams }: { streams: DayCloseStream[] }) {
  return (
    <div className={cn("grid gap-3", streams.length > 1 && "sm:grid-cols-2")}>
      {streams.map((row) => (
        <section
          key={row.stream}
          aria-label={names[row.stream]()}
          className="grid content-start gap-2 rounded-lg bg-subtle p-3.5 text-sm"
        >
          <h3 className="font-semibold text-foreground">{names[row.stream]()}</h3>
          <dl className="grid gap-1.5">
            <Line label={m.closing_recon_expected()} amount={row.expectedAmount} />
            <Line label={m.closing_recon_counted()} amount={row.countedAmount} />
          </dl>
          <p
            className={cn(
              "font-medium first-letter:uppercase",
              row.differenceAmount === 0 ? "text-success" : "text-warning",
            )}
          >
            {cashDifference(row.differenceAmount)}
          </p>
          {row.differenceAmount !== 0 && (
            <p className="text-muted-foreground">{m.closing_stream_unposted()}</p>
          )}
        </section>
      ))}
    </div>
  );
}

function Line({ label, amount }: { label: string; amount: number }) {
  return (
    <div className="flex flex-wrap items-baseline justify-between gap-2">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="font-medium text-foreground tabular">{formatRupiah(amount)}</dd>
    </div>
  );
}
