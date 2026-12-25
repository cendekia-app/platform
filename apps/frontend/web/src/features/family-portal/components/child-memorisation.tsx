import type { ChildTahfizh, Deposit, JuzExam } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { BookOpenTextIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";

import { Facts } from "~/components/display/fact-list";
import { JuzMap } from "~/components/display/juz-map";
import { plainDay, shortDay } from "~/lib/day-text";
import { examText, fluencyName, kindName } from "~/lib/memorisation";
import { passageText } from "~/lib/mushaf";

import { childMemorisationQuery } from "../hooks/child-api";
import { PartCard, PartNote } from "./part-card";

const recent = 3;

/** How far the child is in memorising the Quran, and what the teacher heard last (0061 FR-009). */
export function ChildMemorisation({ child }: { child: string }) {
  const query = useQuery(childMemorisationQuery(child));
  return (
    <PartCard title={m.hafalan_title()} icon={<BookOpenTextIcon />} query={query} only>
      {(data) =>
        data.deposits.length === 0 && data.exams.length === 0 && !data.goal ? (
          <PartNote>{m.hafalan_none()}</PartNote>
        ) : (
          <Progress {...data} />
        )
      }
    </PartCard>
  );
}

function Progress({ completeJuz, verses, goal, juz, deposits, exams }: ChildTahfizh) {
  const [all, showAll] = useState(false);
  return (
    <div className="flex flex-col gap-5">
      <Facts
        items={[
          {
            label: m.hafalan_juz(),
            value: m.hafalan_juz_count({ count: formatNumber(completeJuz) }),
            strong: true,
          },
          { label: m.hafalan_verses(), value: formatNumber(verses) },
          ...(goal
            ? [
                {
                  label: m.hafalan_goal(),
                  value: m.hafalan_goal_by({
                    count: formatNumber(goal.juz),
                    date: plainDay(goal.by),
                  }),
                },
              ]
            : []),
        ]}
      />
      <Part title={m.hafalan_map()}>
        <JuzMap juz={juz} />
      </Part>
      {exams.length > 0 && (
        <Part title={m.hafalan_exams()}>
          <ul className="divide-y">
            {exams.map((exam) => (
              <Exam key={exam.id} exam={exam} />
            ))}
          </ul>
        </Part>
      )}
      <Part title={m.hafalan_deposits()}>
        <ul className="divide-y">
          {(all ? deposits : deposits.slice(0, recent)).map((deposit) => (
            <Heard key={deposit.id} deposit={deposit} />
          ))}
        </ul>
        {!all && deposits.length > recent && (
          <Button className="min-h-11 self-start" onClick={() => showAll(true)}>
            {m.deposit_more()}
          </Button>
        )}
      </Part>
    </div>
  );
}

const Part = ({ title, children }: { title: string; children: ReactNode }) => (
  <section className="flex flex-col gap-2">
    <h3 className="text-sm font-medium">{title}</h3>
    {children}
  </section>
);

function Heard({ deposit: d }: { deposit: Deposit }) {
  const facts = [
    kindName[d.kind](),
    ...(d.kind === "earlier" ? [] : [fluencyName[d.fluency]().toLocaleLowerCase()]),
    shortDay(d.heardOn),
  ];
  return <Line title={passageText(d.first, d.last)} facts={facts} note={d.note} />;
}

function Exam({ exam: e }: { exam: JuzExam }) {
  const facts = [
    e.passed ? m.hafalan_passed() : m.hafalan_failed(),
    m.hafalan_mark({ mark: formatNumber(e.mark) }),
    shortDay(e.heldOn),
  ];
  return <Line title={examText(e)} facts={facts} note={e.note} />;
}

const Line = ({ title, facts, note }: { title: string; facts: string[]; note: string }) => (
  <li className="flex flex-col gap-0.5 py-2.5 text-sm">
    <span className="font-medium wrap-anywhere tabular">{title}</span>
    <span className="text-muted-foreground tabular">{facts.join(", ")}</span>
    {note && <p className="wrap-anywhere whitespace-pre-line">{note}</p>}
  </li>
);
