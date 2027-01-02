import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { useQueries } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { type ReactNode, useId, useState } from "react";

import type { FileRoutesByTo } from "~/app/route-tree.gen";

const previewSize = 2;

export type WaitingTopic = {
  /** Where the topic's data lives in the query cache, so a decision on its own page refreshes the count here. */
  key: readonly [area: string, topic: string];
  /** Whether this person acts on it. A topic they cannot act on is never asked for. */
  shown: boolean;
  label: () => string;
  /** What the count means; a decision unless said otherwise. */
  waiting?: (inputs: { count: string }) => string;
  to: keyof FileRoutesByTo;
  tab?: string;
  load: (unit: string) => Promise<{ items: unknown[]; nextCursor?: string }>;
};

/** Work that is done on its own page, next to the records it changes: how much waits, and the way there. */
export function WaitingWork({
  unit,
  topics,
  empty,
  preview = false,
}: {
  unit: string;
  topics: readonly WaitingTopic[];
  /** Shown once every topic is read and nothing waits. Without it nothing is shown. */
  empty?: ReactNode;
  preview?: boolean;
}) {
  const listId = useId();
  const [expanded, setExpanded] = useState(false);
  const shown = topics.filter((topic) => topic.shown);
  const results = useQueries({
    queries: shown.map(({ key: [area, topic], load }) => ({
      queryKey: [area, unit, "waiting", topic],
      // A colleague's decision shows on a page that stays open, within the two minutes of 0027 NFR-002.
      refetchInterval: 90_000,
      queryFn: async () => {
        const { items, nextCursor } = await load(unit);
        return { count: items.length, more: !!nextCursor };
      },
    })),
  });
  const waiting = shown.flatMap((topic, at) => {
    const data = results[at]?.data;
    return data?.count ? [{ ...topic, count: `${data.count}${data.more ? "+" : ""}` }] : [];
  });
  const unread = shown.filter((_, at) => results[at]?.isError);
  if (!waiting.length && !unread.length)
    return results.some(({ isPending }) => isPending) ? null : empty;
  const canExpand = preview && waiting.length > previewSize;
  const visible = canExpand && !expanded ? waiting.slice(0, previewSize) : waiting;
  return (
    <Card className={canExpand && expanded ? "min-w-full" : undefined}>
      <CardHeader
        title={m.waiting_elsewhere()}
        description={
          preview && waiting.length > 0 && m.waiting_topics({ count: String(waiting.length) })
        }
        actions={
          canExpand && (
            <Button
              aria-controls={listId}
              aria-expanded={expanded}
              onClick={() => setExpanded(!expanded)}
            >
              {expanded ? m.waiting_collapse() : m.waiting_show_all()}
            </Button>
          )
        }
      />
      <ul id={listId} className="divide-y">
        {visible.map(({ key, label, waiting: say = m.fee_decisions_waiting, count, to, tab }) => (
          <li key={key.join()} className="flex min-h-14 items-center gap-3 px-5 py-2.5">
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
      {unread.length > 0 && (
        <p role="alert" className="border-t px-5 py-3 text-sm first:border-t-0">
          {m.waiting_unread({ topics: unread.map(({ label }) => label()).join(", ") })}
        </p>
      )}
    </Card>
  );
}
