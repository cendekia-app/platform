import { m } from "@cendekia/i18n/messages";
import { Block } from "@cendekia/ui/components/page";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useQueries } from "@tanstack/react-query";

import { StatCard, type StatCardProps } from "./stat-card";

export type FigureTopic = Pick<StatCardProps, "icon" | "route"> & {
  /** Where the figure lives in the query cache, so a change on its own page refreshes it here. */
  key: readonly [area: string, topic: string, ...string[]];
  /** Whether this person may read it here. A topic they cannot read is never asked for. */
  shown: boolean;
  title: () => string;
  /** Null when there is nothing to say today, such as attendance on a holiday. */
  load: (
    unit: string,
  ) => Promise<Pick<StatCardProps, "value" | "money" | "of" | "facts" | "meter"> | null>;
};

export function figureKey(unit: string, [area, topic, ...scope]: FigureTopic["key"]) {
  return [area, unit, "figure", topic, ...scope] as const;
}

/** One card per module, each read on its own: one that fails says so and leaves the others standing. */
export function Figures({ unit, topics }: { unit: string; topics: readonly FigureTopic[] }) {
  const shown = topics.filter((topic) => topic.shown);
  const results = useQueries({
    queries: shown.map(({ key, load }) => ({
      queryKey: figureKey(unit, key),
      queryFn: () => load(unit),
    })),
  });
  const cards = shown.flatMap(({ key, icon, route, title }, at) => {
    const result = results[at];
    if (result?.isSuccess && result.data === null) return [];
    const id = key.join();
    if (result?.isSuccess && result.data)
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
  return (
    <Block className="flex flex-wrap gap-3 *:grow *:basis-full @xs:*:basis-2/5 @4xl:*:basis-40">
      {cards}
    </Block>
  );
}
