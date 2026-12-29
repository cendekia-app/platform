import { levelInfo } from "@cendekia/core/organization";
import { formatDate, formatIsoDate, formatMonthYear, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { RankBars, TrendArea } from "@cendekia/ui/charts/plain-charts";
import { SegmentRing } from "@cendekia/ui/charts/segment-ring";
import { TONE_BG } from "@cendekia/ui/charts/use-chart-colors";
import { OrgAvatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { AcademicCapIcon, BuildingLibraryIcon, LifebuoyIcon } from "@heroicons/react/24/outline";
import { Link } from "@tanstack/react-router";
import { type ReactNode, useState } from "react";

import { agreementState } from "~/lib/agreement-state";
import { useDirectory } from "~/lib/directory";
import { useAgreements } from "~/lib/use-agreements";
import { useChainBreaks } from "~/lib/use-chain-breaks";
import { useIncidents } from "~/lib/use-incidents";
import { usePlans } from "~/lib/use-plans";
import { useRuns } from "~/lib/use-runs";
import { useSignUps } from "~/lib/use-sign-ups";
import { useTickets } from "~/lib/use-tickets";
import { usePendingTopUps } from "~/lib/use-top-ups";

import { Tasks } from "./components/tasks";
import { monthlyTotals } from "./model/growth";
import { worklist } from "./model/worklist";

/** Counts have no halves, so an axis mark between two whole numbers stays blank. */
const whole = (value: number) => (Number.isInteger(value) ? formatNumber(value) : "");

/** A figure, or a dash while it is not known. */
const count = (value: number | undefined) => (value === undefined ? "–" : formatNumber(value));

type Known = Record<"foundations" | "units" | "quota" | "tickets", number | undefined>;
const figures = ({ foundations, units, quota, tickets }: Known) => [
  { icon: <BuildingLibraryIcon />, label: m.console_foundations(), value: count(foundations) },
  { icon: <AcademicCapIcon />, label: m.console_unit(), value: count(units) },
  { label: m.console_quota(), value: count(quota) },
  {
    label: m.console_tickets_open(),
    icon: <LifebuoyIcon />,
    value: count(tickets),
    warn: !!tickets,
  },
];

/** The state of the business this morning: what needs someone, then how the customers are growing. */
export function OverviewPage() {
  const [today] = useState(() => formatIsoDate(new Date()));
  const { query, foundations, units } = useDirectory();
  const agreements = useAgreements();
  const { planName } = usePlans();
  const breaks = useChainBreaks(false);
  const incidents = useIncidents();
  const runs = useRuns();
  const topUps = usePendingTopUps();
  const signUps = useSignUps("submitted");
  const tickets = useTickets({ status: "open" });
  const running = (agreements.data ?? []).filter((item) =>
    ["active", "ending"].includes(agreementState(item, today)),
  );
  const tasks = worklist(
    {
      breaks: breaks.items,
      incidents: incidents.items,
      runs: runs.items,
      topUps: topUps.items,
      signUps: signUps.items,
      tickets: tickets.items,
      agreements: agreements.data ?? [],
    },
    today,
  );
  const lists = [breaks, incidents, runs, topUps, signUps, tickets];
  const missing = [
    { list: query, name: m.console_foundations() },
    { list: agreements, name: m.console_agreements() },
    { list: tickets, name: m.console_support() },
    { list: signUps, name: m.console_signups() },
    { list: topUps, name: m.prepaid_credits() },
    { list: runs, name: m.console_nav_runs() },
    { list: incidents, name: m.console_incidents() },
    { list: breaks, name: m.console_audit() },
  ].flatMap(({ list, name }) => (list.error ? name : []));
  return (
    <Page>
      <PageHeader title={m.console_overview()} meta={[formatDate(new Date(today))]} />
      {missing.length > 0 && (
        <Block>
          <Notice tone="warning" title={m.console_missing({ parts: missing.join(", ") })} />
        </Block>
      )}
      <Block>
        <FigureStrip
          className="@4xl:grid-cols-4"
          items={figures({
            foundations: query.data && foundations.length,
            units: query.data && units.length,
            quota: agreements.data && running.reduce((sum, item) => sum + item.studentQuota, 0),
            tickets: tickets.loading || tickets.error ? undefined : tickets.items.length,
          })}
        />
      </Block>
      <Block className="grid gap-3 @4xl:grid-cols-3">
        <div className="min-w-0 @4xl:col-span-2">
          <Tasks tasks={tasks} loading={lists.some((list) => list.loading)} />
        </div>
        <PlansInUse
          plans={running.map((item) => planName(item.planCode))}
          known={!agreements.isPending && !agreements.error}
        />
      </Block>
      <Block className="grid gap-3 @4xl:grid-cols-3">
        <Card className="@4xl:col-span-2">
          <CardHeader title={m.console_growth()} />
          <CardBody>
            {foundations.length ? (
              <TrendArea
                name={m.console_foundations()}
                format={whole}
                points={monthlyTotals(
                  foundations.map((item) => item.createdAt),
                  today,
                ).map(({ month, total }) => ({
                  label: formatMonthYear(month),
                  value: total,
                }))}
              />
            ) : (
              <Nothing>{m.console_foundations_none_next()}</Nothing>
            )}
          </CardBody>
        </Card>
        <Levels kinds={units.map((unit) => levelInfo(unit.level).label)} />
      </Block>
      {foundations.length > 0 && (
        <Block>
          <Newest />
        </Block>
      )}
    </Page>
  );
}

function Nothing({ children }: { children: ReactNode }) {
  return <EmptyState title={m.console_no_data()} description={children} />;
}

/** How many of each word there are, the most common first. */
function tally(words: string[]) {
  const counts = new Map<string, number>();
  for (const word of words) counts.set(word, (counts.get(word) ?? 0) + 1);
  return [...counts]
    .map(([label, value]) => ({ label, value }))
    .toSorted((a, b) => b.value - a.value);
}

const tones = ["blue", "teal", "amber", "warm", "pale"] as const;

/** Running licences by plan; past the fifth colour the rest share one slice. */
function PlansInUse({ plans, known }: { plans: string[]; known: boolean }) {
  const all = tally(plans);
  const kept = all.length > tones.length ? all.slice(0, tones.length - 1) : all;
  const rest = all.slice(kept.length).reduce((sum, item) => sum + item.value, 0);
  const slices = [...kept, ...(rest ? [{ label: m.console_other(), value: rest }] : [])].map(
    ({ label, value }, index) => ({ name: label, value, tone: tones[index] ?? "pale" }),
  );
  return (
    <Card>
      <CardHeader title={m.console_plans_in_use()} />
      <CardBody className="flex flex-col gap-4">
        {slices.length ? (
          <>
            <SegmentRing
              data={slices}
              format={formatNumber}
              center={{ label: m.console_agreements(), value: formatNumber(plans.length) }}
            />
            <ul className="flex flex-col gap-2 text-sm">
              {slices.map(({ name, value, tone }) => (
                <li key={name} className="flex items-center gap-2.5">
                  <span aria-hidden className={`size-2 rounded-full ${TONE_BG[tone]}`} />
                  <span className="min-w-0 flex-1 truncate text-muted-foreground">{name}</span>
                  <span className="font-medium tabular">{formatNumber(value)}</span>
                </li>
              ))}
            </ul>
          </>
        ) : (
          <Nothing>{known ? m.console_agreements_none_next() : undefined}</Nothing>
        )}
      </CardBody>
    </Card>
  );
}

function Levels({ kinds }: { kinds: string[] }) {
  return (
    <Card>
      <CardHeader title={m.console_levels()} />
      <CardBody>
        {kinds.length ? (
          <RankBars data={tally(kinds)} format={whole} />
        ) : (
          <Nothing>{m.console_units_none_next()}</Nothing>
        )}
      </CardBody>
    </Card>
  );
}

/** The latest customers, since the first weeks are when they need the team most. */
function Newest() {
  const { foundations, units } = useDirectory();
  const newest = foundations.toSorted((a, b) => b.createdAt.localeCompare(a.createdAt)).slice(0, 5);
  return (
    <Card>
      <CardHeader
        title={m.console_newest()}
        actions={
          <Button asChild variant="ghost" size="sm">
            <Link to="/foundations">{m.console_see_all()}</Link>
          </Button>
        }
      />
      <ul className="flex flex-col p-1.5">
        {newest.map(({ id, name, createdAt }) => (
          <li key={id}>
            <Link
              to="/foundations/$foundationId"
              params={{ foundationId: id }}
              className="flex items-center gap-3 rounded-lg px-3.5 py-2.5 text-sm transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus"
            >
              <OrgAvatar name={name} size="md" />
              <span className="min-w-0 flex-1 truncate font-medium">{name}</span>
              <span className="hidden text-muted-foreground tabular sm:block">
                {m.console_schools({
                  count: formatNumber(units.filter((unit) => unit.foundationId === id).length),
                })}
              </span>
              <span className="w-32 shrink-0 text-right text-muted-foreground tabular">
                {formatDate(new Date(createdAt))}
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </Card>
  );
}
