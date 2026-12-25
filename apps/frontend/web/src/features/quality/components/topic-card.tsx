import type { EvaluationTopic, Improvement } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Block } from "@cendekia/ui/components/page";
import { CaretRightIcon } from "@phosphor-icons/react";

import { byComponent, levelName, levelTone } from "../model/evaluation";

/** The items of each component with what the school thinks of them. */
export function TopicCard({
  items,
  improvements,
  onOpen,
}: {
  items: readonly EvaluationTopic[];
  improvements: readonly Improvement[];
  onOpen: (number: number) => void;
}) {
  const plans = (number: number) =>
    improvements.filter(({ item, cancelled }) => item === number && !cancelled).length;
  return byComponent(items).map(({ component, topics }) => (
    <Block key={component}>
      <Card>
        <CardHeader title={component} icon={false} />
        <ul className="divide-y" aria-label={component}>
          {topics.map((topic) => (
            <li key={topic.number}>
              <button
                type="button"
                onClick={() => onOpen(topic.number)}
                className="flex min-h-14 w-full items-start gap-3 px-5 py-3.5 text-left text-sm outline-none hover:bg-subtle focus-visible:shadow-focus"
              >
                <span className="w-6 shrink-0 font-semibold text-muted-foreground tabular">
                  {topic.number}
                </span>
                <span className="flex min-w-0 flex-1 flex-col gap-2 @2xl:flex-row @2xl:items-start">
                  <span className="min-w-0 flex-1">{topic.text}</span>
                  <span className="flex flex-wrap items-center gap-2 @2xl:justify-end">
                    {plans(topic.number) > 0 && (
                      <span className="text-xs text-muted-foreground">
                        {m.fix_count({ count: plans(topic.number) })}
                      </span>
                    )}
                    <Badge tone={levelTone(topic.level)}>{levelName(topic.level)}</Badge>
                  </span>
                </span>
                <CaretRightIcon
                  aria-hidden
                  className="mt-0.5 size-4 shrink-0 text-faint-foreground"
                />
              </button>
            </li>
          ))}
        </ul>
      </Card>
    </Block>
  ));
}
