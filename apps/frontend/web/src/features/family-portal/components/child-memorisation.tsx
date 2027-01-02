import type { ChildTahfizh, Deposit, ReadingBook, TahfizhExam } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { BookOpenTextIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";

import { Facts } from "~/components/display/fact-list";
import { JuzMap } from "~/components/display/juz-map";
import { SyahadahButton } from "~/components/documents/syahadah";
import { plainDay, shortDay } from "~/lib/day-text";
import {
  examText,
  fluencyName,
  goalFacts,
  heardText,
  kindName,
  readOnText,
  readsHere,
} from "~/lib/memorisation";
import { useRepositories } from "~/providers/repositories";

import { childMemorisationQuery } from "../hooks/child-api";
import { PartCard, PartNote } from "./part-card";

const recent = 3;

/** How far the child is in memorising and reading the Quran, and what the teacher heard last (0061 FR-009). */
export function ChildMemorisation({ child }: { child: string }) {
  const query = useQuery(childMemorisationQuery(child));
  return (
    <PartCard title={m.hafalan_title()} icon={<BookOpenTextIcon />} query={query} only>
      {(data) =>
        data.deposits.length === 0 && data.exams.length === 0 && !data.goal ? (
          <PartNote>{m.hafalan_none()}</PartNote>
        ) : (
          <Progress key={child} child={child} {...data} />
        )
      }
    </PartCard>
  );
}

function Progress(progress: ChildTahfizh & { child: string }) {
  const { completeJuz, verses, goal, juz, deposits, exams, books, readOn } = progress;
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
          ...(readsHere(progress)
            ? [{ label: m.hafalan_read_on(), value: readOnText(readOn, books) }]
            : []),
          ...goalFacts(goal, books, plainDay),
        ]}
      />
      {verses > 0 && (
        <Part title={m.hafalan_map()}>
          <JuzMap juz={juz} />
        </Part>
      )}
      {exams.length > 0 && (
        <Part title={m.hafalan_exams()}>
          <ul className="divide-y">
            {exams.map((exam) => (
              <Exam key={exam.id} exam={exam} books={books} child={progress.child} />
            ))}
          </ul>
        </Part>
      )}
      <Part title={m.hafalan_deposits()}>
        <ul className="divide-y">
          {(all ? deposits : deposits.slice(0, recent)).map((deposit) => (
            <Heard key={deposit.id} deposit={deposit} books={books} />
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

type Books = readonly ReadingBook[];

function Heard({ deposit: d, books }: { deposit: Deposit; books: Books }) {
  const facts = [
    kindName[d.kind](),
    ...(d.kind === "earlier" ? [] : [fluencyName[d.fluency]().toLocaleLowerCase()]),
    shortDay(d.heardOn),
  ];
  return <Line title={heardText(d, books)} facts={facts} note={d.note} />;
}

function Exam({ exam: e, books, child }: { exam: TahfizhExam; books: Books; child: string }) {
  const facts = [
    e.passed ? m.hafalan_passed() : m.hafalan_failed(),
    m.hafalan_mark({ mark: formatNumber(e.mark) }),
    shortDay(e.heldOn),
  ];
  return (
    <Line title={examText(e, books)} facts={facts} note={e.note}>
      {e.certified && <ChildPaper child={child} exam={e.id} />}
    </Line>
  );
}

function ChildPaper({ child, exam }: { child: string; exam: string }) {
  const { syahadah } = useRepositories();
  return <SyahadahButton read={() => syahadah.child(child, exam)} />;
}

const Line = ({
  title,
  facts,
  note,
  children,
}: {
  title: string;
  facts: string[];
  note: string;
  children?: ReactNode;
}) => (
  <li className="flex flex-col gap-0.5 py-2.5 text-sm">
    <span className="font-medium wrap-anywhere tabular">{title}</span>
    <span className="text-muted-foreground tabular">{facts.join(", ")}</span>
    {note && <p className="wrap-anywhere whitespace-pre-line">{note}</p>}
    {children}
  </li>
);
