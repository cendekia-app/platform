import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

export type WaitingTopic = {
  key: string;
  /** Whether this person decides it. A topic they cannot act on is never asked for. */
  shown: boolean;
  label: () => string;
  /** What the count means; a decision unless said otherwise. */
  waiting?: (inputs: { count: string }) => string;
  to:
    | "/billing/fees"
    | "/billing/relief"
    | "/billing/payments"
    | "/billing/receivables"
    | "/billing/cash"
    | "/savings/handovers"
    | "/savings/payouts"
    | "/data-quality/transfers";
  tab?: string;
  load: (unit: string) => Promise<{ items: unknown[]; nextCursor?: string }>;
};

/** Work that is decided on its own page, next to the records it changes: how much waits, and the way there. */
export function WaitingWork({
  unit,
  title,
  failed,
  topics,
  queryKey,
}: {
  unit: string;
  title: string;
  failed: string;
  topics: WaitingTopic[];
  queryKey: readonly unknown[];
}) {
  const shown = topics.filter((topic) => topic.shown);
  const { data = [], isError } = useQuery({
    queryKey: [...queryKey, ...shown.map(({ key }) => key)],
    queryFn: () =>
      Promise.all(
        shown.map(async ({ key, load }) => {
          const { items, nextCursor } = await load(unit);
          return { key, count: `${items.length}${nextCursor ? "+" : ""}` };
        }),
      ),
    enabled: shown.length > 0,
  });
  if (isError)
    return (
      <Card className="p-4">
        <p role="alert" className="text-sm">
          {failed}
        </p>
      </Card>
    );
  const waiting = shown.flatMap((topic) => {
    const count = data.find(({ key }) => key === topic.key)?.count ?? "0";
    return count === "0" ? [] : [{ ...topic, count }];
  });
  if (!waiting.length) return null;
  return (
    <Card>
      <CardHeader title={title} />
      <ul className="divide-y">
        {waiting.map(({ key, label, waiting: say = m.fee_decisions_waiting, count, to, tab }) => (
          <li key={key} className="flex min-h-14 items-center gap-3 px-5 py-2.5">
            <span className="flex min-w-0 flex-1 flex-col text-sm">
              <span className="font-medium">{label()}</span>
              <span className="text-muted-foreground tabular">{say({ count })}</span>
            </span>
            <Button asChild className="pointer-coarse:min-h-11">
              <Link
                to={to}
                search={(previous) => ({ ...previous, tab })}
                aria-label={m.fee_decisions_open_named({ name: label() })}
              >
                {m.fee_decisions_open()}
              </Link>
            </Button>
          </li>
        ))}
      </ul>
    </Card>
  );
}
