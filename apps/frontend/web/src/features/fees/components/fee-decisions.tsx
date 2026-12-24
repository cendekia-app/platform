import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { arrearBatches, corrections, handovers, plans, reliefs } from "../hooks/fees-api";
import type { Access } from "../model/access";

type Page = { items: unknown[]; nextCursor?: string };
type Topic = {
  key: string;
  shown: boolean;
  label: () => string;
  to:
    | "/billing/fees"
    | "/billing/relief"
    | "/billing/payments"
    | "/billing/receivables"
    | "/billing/cash";
  tab?: string;
  load: (unit: string) => Promise<Page>;
};

/** Fee proposals are decided on their own pages, next to the records they change; this says how many wait on each. */
export function FeeDecisions({ unit, can }: { unit: string; can: Access }) {
  const topics: Topic[] = [
    {
      key: "plans",
      shown: can.publishPlan,
      label: m.nav_fee_types,
      to: "/billing/fees",
      load: (id) => plans(id, "draft"),
    },
    {
      key: "reliefs",
      shown: can.decideRelief,
      label: m.nav_relief,
      to: "/billing/relief",
      load: (id) => reliefs(id, "proposed"),
    },
    {
      key: "corrections",
      shown: can.decideCorrection,
      label: m.fee_corrections,
      to: "/billing/payments",
      tab: "corrections",
      load: (id) => corrections(id, "proposed"),
    },
    {
      key: "opening",
      shown: can.decideArrears,
      label: m.fee_kind_opening_arrear,
      to: "/billing/receivables",
      tab: "opening",
      load: (id) => arrearBatches(id, "proposed"),
    },
    {
      key: "handovers",
      shown: can.resolve,
      label: m.nav_fee_cash,
      to: "/billing/cash",
      load: (id) => handovers(id, "disputed"),
    },
  ];
  const shown = topics.filter((topic) => topic.shown);
  const { data = [], isError } = useQuery({
    queryKey: ["fees", unit, "decisions", ...shown.map(({ key }) => key)],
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
          {m.fee_decisions_failed()}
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
      <CardHeader title={m.fee_decisions()} />
      <ul className="divide-y">
        {waiting.map(({ key, label, count, to, tab }) => (
          <li key={key} className="flex min-h-14 items-center gap-3 px-4 py-2">
            <span className="flex min-w-0 flex-1 flex-col text-sm">
              <span className="font-medium">{label()}</span>
              <span className="text-muted-foreground tabular">
                {m.fee_decisions_waiting({ count })}
              </span>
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
