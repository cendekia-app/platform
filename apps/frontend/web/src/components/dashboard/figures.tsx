import { m } from "@cendekia/i18n/messages";
import { Block } from "@cendekia/ui/components/page";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { cn } from "@cendekia/ui/lib/utils";
import { useQueries } from "@tanstack/react-query";

import { StatCard, type StatCardProps } from "./stat-card";

export type FigureTopic = Pick<StatCardProps, "icon" | "route"> & {
  /** Where the figure lives in the query cache, so a change on its own page refreshes it here. */
  key: readonly [area: string, topic: string];
  /** Whether this person may read it here. A topic they cannot read is never asked for. */
  shown: boolean;
  title: () => string;
  /** Null when there is nothing to say today, such as attendance on a holiday. */
  load: (
    unit: string,
  ) => Promise<Pick<StatCardProps, "value" | "money" | "of" | "facts" | "meter"> | null>;
};

/** Columns per card count, so a module the school does not have leaves no gap. */
const columns = [
  "",
  "",
  "@md:grid-cols-2",
  "@md:grid-cols-2 @4xl:grid-cols-3",
  "@md:grid-cols-2 @5xl:grid-cols-4",
  "@md:grid-cols-2 @4xl:grid-cols-3 @6xl:grid-cols-5",
];

/** One card per module, each read on its own: one that fails says so and leaves the others standing. */
export function Figures({ unit, topics }: { unit: string; topics: readonly FigureTopic[] }) {
  const shown = topics.filter((topic) => topic.shown);
  const results = useQueries({
    queries: shown.map(({ key: [area, topic], load }) => ({
      queryKey: [area, unit, "figure", topic],
      queryFn: () => load(unit),
    })),
  });
  const cards = shown.flatMap(({ key, icon, route, title }, at) => {
    const result = results[at];
    if (result?.data === null) return [];
    const id = key.join();
    if (result?.data)
      return [<StatCard key={id} icon={icon} title={title()} route={route} {...result.data} />];
    if (result?.isError)
      return [
        <StatCard
          key={id}
          icon={icon}
          title={title()}
          route={route}
          value="–"
          note={m.dashboard_unread()}
        />,
      ];
    return [<Skeleton key={id} className="h-44 rounded-xl" />];
  });
  if (cards.length === 0) return null;
  return <Block className={cn("grid gap-3", columns[cards.length])}>{cards}</Block>;
}
