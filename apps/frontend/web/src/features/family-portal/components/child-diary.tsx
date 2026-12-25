import type { ChildDiaryDay } from "@cendekia/api-client/preschool";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { NotebookIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Facts } from "~/components/display/fact-list";
import { mealName, moodName } from "~/lib/daily-note";
import { longDay } from "~/lib/day-text";

import { childDiaryQuery } from "../hooks/child-api";
import { PartCard, PartNote } from "./part-card";
import { ReaderRow } from "./reader-row";

const recentDays = 3;

/** How the child's days at school went, in the teacher's words (0060 FR-012). */
export function ChildDiary({ child }: { child: string }) {
  const query = useQuery(childDiaryQuery(child));
  const [all, showAll] = useState(false);
  return (
    <PartCard title={m.day_title()} icon={<NotebookIcon />} query={query} only>
      {({ items }) =>
        items.length === 0 ? (
          <PartNote>{m.day_none()}</PartNote>
        ) : (
          <>
            <ul className="divide-y divide-border">
              {(all ? items : items.slice(0, recentDays)).map((day) => (
                <Day key={day.day} day={day} />
              ))}
            </ul>
            {!all && items.length > recentDays && (
              <Button className="mt-3 min-h-11 self-start" onClick={() => showAll(true)}>
                {m.deposit_more()}
              </Button>
            )}
          </>
        )
      }
    </PartCard>
  );
}

function Day({ day }: { day: ChildDiaryDay }) {
  const facts = [
    ...(day.meal ? [{ label: m.meal_label(), value: mealName[day.meal]() }] : []),
    ...(day.mood ? [{ label: m.mood_label(), value: moodName[day.mood]() }] : []),
  ];
  return (
    <ReaderRow title={longDay(day.day)} about={day.note || day.activity} subtitle={m.day_title()}>
      <div className="flex flex-col gap-5">
        {(day.note || facts.length > 0) && (
          <section>
            <h3 className="font-medium">{m.day_child()}</h3>
            {day.note && <p className="mt-1 wrap-anywhere whitespace-pre-line">{day.note}</p>}
            {facts.length > 0 && <Facts items={facts} className="mt-1" />}
          </section>
        )}
        <section>
          <h3 className="font-medium">{m.day_class()}</h3>
          <p className="mt-1 wrap-anywhere whitespace-pre-line">{day.activity}</p>
        </section>
        <p className="text-sm text-muted-foreground">
          {m.day_updated({ time: formatDateTime(new Date(day.updatedAt)) })}
        </p>
      </div>
    </ReaderRow>
  );
}
