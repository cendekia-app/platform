import type {
  ChildCompetencyTest,
  ChildInternship,
  ChildVacancy,
  ChildVocational as Vocational,
  InternshipEntry,
} from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { BriefcaseIcon, NotePencilIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";
import { InternshipMarks } from "~/components/display/internship-marks";
import { shortDay, shortPlainDay } from "~/lib/day-text";
import {
  entryStatuses,
  markFacts,
  outcomes,
  periodText,
  testPatterns,
  visitWays,
  workModes,
} from "~/lib/vocational";

import { childVocationalQuery } from "../hooks/child-api";
import { JournalSheet } from "./journal-sheet";
import { PartCard } from "./part-card";
import { ReaderRow } from "./reader-row";

/** The pupil's internship, competency tests and the vacancies of partners (0066 FR-014). */
export function ChildVocational({ child }: { child: string }) {
  const client = useQueryClient();
  const query = useQuery(childVocationalQuery(child));
  const [writing, write] = useState<ChildInternship>();
  return (
    <>
      <PartCard title={m.pkl_title()} icon={<BriefcaseIcon />} query={query} only>
        {(data) => <Content data={data} onWrite={write} />}
      </PartCard>
      {writing && (
        <JournalSheet
          child={child}
          internship={writing}
          onSaved={() => {
            void client.invalidateQueries({ queryKey: childVocationalQuery(child).queryKey });
            toast.success(m.pkl_journal_saved());
            write(undefined);
          }}
          onClose={() => write(undefined)}
        />
      )}
    </>
  );
}

function Content({
  data: { internships, tests, vacancies, today },
  onWrite,
}: {
  data: Vocational;
  onWrite: (internship: ChildInternship) => void;
}) {
  // The server fills `writable` for the pupil only; guardians read the journal.
  const current = internships.find(({ writable }) => writable.length > 0);
  return (
    <div className="flex flex-col gap-5">
      {current && (
        <Button variant="primary" className="min-h-11 self-start" onClick={() => onWrite(current)}>
          <NotePencilIcon aria-hidden />
          {m.pkl_journal_write()}
        </Button>
      )}
      {internships.length > 0 && (
        <Part title={m.pkl_internship()}>
          {internships.map((internship) => (
            <Internship key={internship.id} {...{ internship, today }} />
          ))}
        </Part>
      )}
      {tests.length > 0 && (
        <Part title={m.pkl_tests()}>
          {tests.map((test) => (
            <Test key={test.id} test={test} />
          ))}
        </Part>
      )}
      {vacancies.length > 0 && (
        <Part title={m.pkl_vacancies()}>
          {vacancies.map((vacancy) => (
            <Vacancy key={vacancy.id} vacancy={vacancy} />
          ))}
        </Part>
      )}
    </div>
  );
}

const Part = ({ title, children }: { title: string; children: ReactNode }) => (
  <section aria-label={title}>
    <h3 className="text-sm font-medium text-muted-foreground">{title}</h3>
    <ul className="divide-y divide-border">{children}</ul>
  </section>
);

function standingOf({ assessment, starts, ends }: ChildInternship, today: string) {
  if (assessment) return <Badge tone="success">{m.pkl_assessed()}</Badge>;
  if (starts > today) return <Badge>{m.pkl_coming()}</Badge>;
  return ends < today ? (
    <Badge>{m.pkl_ended()}</Badge>
  ) : (
    <Badge tone="info">{m.pkl_running()}</Badge>
  );
}

const Internship = ({ internship, today }: { internship: ChildInternship; today: string }) => (
  <ReaderRow
    title={internship.partner}
    about={periodText(internship)}
    badge={standingOf(internship, today)}
  >
    <div className="flex flex-col gap-6">
      <Facts
        items={[
          { label: m.pkl_address(), value: internship.address },
          { label: m.pkl_contact(), value: internship.contact },
          { label: m.pkl_mode(), value: workModes[internship.mode]() },
          { label: m.pkl_mentor(), value: internship.mentor },
          { label: m.pkl_supervisor(), value: internship.supervisor },
        ].filter(({ value }) => value !== "")}
      />
      {internship.assessment && (
        <section>
          <h3 className="font-medium">{m.pkl_assessment()}</h3>
          <InternshipMarks assessment={internship.assessment} journal={internship.journal} />
        </section>
      )}
      {internship.followed.length > 0 && (
        <section>
          <h3 className="font-medium">{m.pkl_followed()}</h3>
          <ul className="divide-y divide-border">
            {internship.followed.map(({ day, way, note }) => (
              <li key={day} className="flex flex-col gap-1 py-2.5 text-sm wrap-anywhere">
                <span className="font-medium">{shortDay(day)}</span>
                <span className="text-muted-foreground">{visitWays[way]()}</span>
                <span className="whitespace-pre-line">{note}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
      <section>
        <h3 className="font-medium">{m.pkl_journal()}</h3>
        {internship.journal.length === 0 ? (
          <p className="text-sm text-muted-foreground">{m.pkl_journal_none()}</p>
        ) : (
          <ul className="divide-y divide-border">
            {internship.journal.map((entry) => (
              <Entry key={entry.day} entry={entry} />
            ))}
          </ul>
        )}
      </section>
    </div>
  </ReaderRow>
);

function Entry({ entry: { day, status, text, read } }: { entry: InternshipEntry }) {
  const { name, tone } = entryStatuses[status];
  return (
    <li className="flex flex-col gap-1 py-2.5 text-sm wrap-anywhere">
      <span className="flex flex-wrap items-center gap-2">
        <span className="font-medium">{shortDay(day)}</span>
        <Badge tone={tone}>{name()}</Badge>
        {read && <span className="text-muted-foreground">{m.pkl_read()}</span>}
      </span>
      <span className="whitespace-pre-line">{text}</span>
    </li>
  );
}

function Test({ test }: { test: ChildCompetencyTest }) {
  const { scheme, on, body, pattern, place, result } = test;
  const outcome = result && outcomes[result.outcome];
  return (
    <ReaderRow
      title={scheme}
      about={shortDay(on)}
      badge={
        outcome ? (
          <Badge tone={outcome.tone}>{outcome.name()}</Badge>
        ) : (
          <Badge tone="info">{m.pkl_test_waiting()}</Badge>
        )
      }
    >
      <Facts
        items={[
          { label: m.pkl_pattern(), value: testPatterns[pattern]() },
          { label: m.pkl_test_body(), value: body },
          { label: m.pkl_test_place(), value: place },
          ...(result ? markFacts(result) : []),
        ].filter(({ value }) => value !== "")}
      />
    </ReaderRow>
  );
}

const Vacancy = ({
  vacancy: { title, partner, address, description, how, until },
}: {
  vacancy: ChildVacancy;
}) => (
  <ReaderRow title={title} about={partner} badge={false}>
    <div className="flex flex-col gap-5">
      <p className="wrap-anywhere whitespace-pre-line">{description}</p>
      <section>
        <h3 className="font-medium">{m.pkl_vacancy_how()}</h3>
        <p className="wrap-anywhere whitespace-pre-line">{how}</p>
      </section>
      <Facts
        items={[
          { label: m.pkl_vacancy_until(), value: shortPlainDay(until) },
          ...(address ? [{ label: m.pkl_address(), value: address }] : []),
        ]}
      />
    </div>
  </ReaderRow>
);
