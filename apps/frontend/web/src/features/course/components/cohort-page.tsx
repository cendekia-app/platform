import type { CourseCohortPage, CourseLearner, CourseSession } from "@cendekia/api-client/course";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  CalendarCheckIcon,
  CalendarPlusIcon,
  PencilSimpleIcon,
  PlusIcon,
  UsersThreeIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";
import { attendedText, isEquivalency, meetingTime, programmeKinds } from "~/lib/course";
import { shortPlainDay } from "~/lib/day-text";

import { courseApi, keys } from "../hooks/course-api";
import {
  cohortStanding,
  learnerStanding,
  sessionsInOrder,
  sessionStanding,
} from "../model/standing";
import { AddLearnerSheet } from "./add-learner-sheet";
import { CohortSheet } from "./cohort-sheet";
import { type LearnerAccess, LearnerSheet } from "./learner-sheet";
import { PlanSheet } from "./plan-sheet";
import { type SessionAccess, SessionSheet } from "./session-sheet";

export type CohortAccess = LearnerAccess & SessionAccess;
type Props = { unit: string; id: string; can: CohortAccess; onBack: () => void };

/** One group: who learns in it and how far they are, and its sessions. */
export function CohortPage(props: Props) {
  const { unit, id, onBack } = props;
  const query = useQuery({
    queryKey: keys.cohort(unit, id),
    queryFn: () => courseApi.cohort(unit, id),
    gcTime: 0,
  });
  if (query.data) return <OpenCohort {...props} page={query.data} />;
  return <LoadingPage query={query} title={m.crs_cohort()} back={m.crs_back()} onBack={onBack} />;
}

type Asked =
  | { sheet: "change" | "add" | "plan" }
  | { sheet: "learner"; id: string }
  | { sheet: "session"; id: string };

function OpenCohort({ unit, page, can, onBack }: Props & { page: CourseCohortPage }) {
  const client = useQueryClient();
  const [asked, ask] = useState<Asked>();
  const { cohort, programme, learners, today } = page;
  const standing = cohortStanding(cohort, today);
  const close = () => ask(undefined);
  const refresh = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
  };
  const add = can.manage && (
    <Button
      variant="primary"
      className="pointer-coarse:min-h-11"
      onClick={() => ask({ sheet: "add" })}
    >
      <PlusIcon aria-hidden />
      {m.crs_learner_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.crs_back()} onBack={onBack}>
            {cohort.name}
          </BackTitle>
        }
        meta={[
          <Badge key="standing" tone={standing.tone}>
            {standing.name()}
          </Badge>,
        ]}
        actions={
          can.manage && (
            <>
              <Button className="pointer-coarse:min-h-11" onClick={() => ask({ sheet: "change" })}>
                <PencilSimpleIcon aria-hidden />
                {m.crs_cohort_change()}
              </Button>
              {learners.length > 0 && add}
            </>
          )
        }
      />
      {isEquivalency(programme.kind) && (
        <Block>
          <Notice tone="info" title={m.crs_equivalency()}>
            {m.crs_equivalency_about()}
          </Notice>
        </Block>
      )}
      <Block className="grid items-start gap-3 @4xl:grid-cols-[3fr_2fr]">
        <Card>
          <CardHeader icon={<UsersThreeIcon />} title={m.crs_learners()} />
          {learners.length > 0 ? (
            <Learners {...{ page, onOpen: (id) => ask({ sheet: "learner", id }) }} />
          ) : (
            <EmptyState
              icon={<UsersThreeIcon />}
              title={m.crs_learners_none()}
              description={can.manage ? m.crs_learners_none_hint() : undefined}
              action={add || undefined}
            />
          )}
        </Card>
        <div className="flex min-w-0 flex-col gap-3">
          <SessionsCard {...{ page }} manage={can.manage} onAsk={ask} />
          <Card>
            <div className="px-5 py-3">
              <Facts items={factsOf(page)} />
            </div>
          </Card>
        </div>
      </Block>
      {asked && (
        <CohortSheets {...{ unit, page, can, asked }} onRefresh={refresh} onClose={close} />
      )}
    </Page>
  );
}

function SessionsCard({
  page: { sessions, today },
  manage,
  onAsk,
}: {
  page: CourseCohortPage;
  manage: boolean;
  onAsk: (asked: Asked) => void;
}) {
  const plan = manage && (
    <Button className="pointer-coarse:min-h-11" onClick={() => onAsk({ sheet: "plan" })}>
      <CalendarPlusIcon aria-hidden />
      {m.crs_plan()}
    </Button>
  );
  return (
    <Card>
      <CardHeader
        icon={<CalendarCheckIcon />}
        title={m.crs_sessions()}
        actions={sessions.length > 0 && plan}
      />
      {sessions.length > 0 ? (
        <Sessions
          sessions={sessionsInOrder(sessions, today)}
          onOpen={(id) => onAsk({ sheet: "session", id })}
        />
      ) : (
        <EmptyState
          icon={<CalendarCheckIcon />}
          title={m.crs_sessions_none()}
          description={manage ? m.crs_sessions_none_hint() : undefined}
          action={plan || undefined}
        />
      )}
    </Card>
  );
}

function CohortSheets({
  unit,
  page: { cohort, programme, learners, today },
  can,
  asked,
  onRefresh,
  onClose,
}: {
  unit: string;
  page: CourseCohortPage;
  can: CohortAccess;
  asked: Asked;
  onRefresh: (text: string) => void;
  onClose: () => void;
}) {
  const settle = (text: string) => {
    onRefresh(text);
    onClose();
  };
  const opened = asked.sheet === "learner" && learners.find(({ id }) => id === asked.id);
  return (
    <>
      {asked.sheet === "change" && (
        <CohortSheet
          unit={unit}
          cohort={cohort}
          onSaved={() => settle(m.crs_cohort_saved())}
          onClose={onClose}
        />
      )}
      {asked.sheet === "add" && (
        <AddLearnerSheet {...{ unit, cohort, today }} onSaved={settle} onClose={onClose} />
      )}
      {asked.sheet === "plan" && (
        <PlanSheet
          {...{ unit, cohort, today }}
          onSaved={() => settle(m.crs_planned_done())}
          onClose={onClose}
        />
      )}
      {opened && (
        <LearnerSheet
          {...{ unit, programme, today, can }}
          learner={opened}
          onSaved={onRefresh}
          onClose={onClose}
        />
      )}
      {asked.sheet === "session" && (
        <SessionSheet unit={unit} id={asked.id} can={can} onSaved={settle} onClose={onClose} />
      )}
    </>
  );
}

const factsOf = ({ cohort, programme }: CourseCohortPage) => [
  { label: m.crs_programme(), value: programme.name },
  { label: m.crs_kind(), value: programmeKinds[programme.kind]() },
  { label: m.crs_starts(), value: shortPlainDay(cohort.starts) },
  { label: m.crs_ends(), value: cohort.ends ? shortPlainDay(cohort.ends) : m.crs_ends_open() },
  {
    label: m.crs_places(),
    value: cohort.places === undefined ? m.crs_places_open() : formatNumber(cohort.places),
  },
  { label: m.crs_pass(), value: formatNumber(programme.pass) },
  { label: m.crs_share(), value: `${formatNumber(programme.share)}%` },
];

function Learners({ page, onOpen }: { page: CourseCohortPage; onOpen: (id: string) => void }) {
  const { learners, programme, today } = page;
  const passed = ({ scores }: CourseLearner) =>
    m.crs_passed_of({
      passed: formatNumber(scores.filter(({ score }) => score >= programme.pass).length),
      all: formatNumber(programme.materials.length),
    });
  return (
    <DataList
      columns={[
        { label: m.crs_learner(), main: true },
        { label: m.crs_attendance(), width: "w-28", hide: "@lg" },
        { label: m.crs_passed(), width: "w-28", hide: "@2xl" },
        { label: m.lvo_status(), width: "w-32", align: "right", strong: true },
      ]}
      rows={learners.map((learner) => {
        const { name, tone } = learnerStanding(learner, programme, today);
        return {
          key: learner.id,
          onClick: () => onOpen(learner.id),
          cells: [
            learner.name,
            attendedText(learner.progress),
            passed(learner),
            <Badge key="standing" tone={tone}>
              {name()}
            </Badge>,
          ],
        };
      })}
    />
  );
}

const shownSessions = 8;

function Sessions({
  sessions,
  onOpen,
}: {
  sessions: readonly CourseSession[];
  onOpen: (id: string) => void;
}) {
  const [all, showAll] = useState(false);
  return (
    <>
      <DataList
        columns={[
          { label: m.crs_session(), main: true },
          { label: m.lvo_status(), width: "w-36", align: "right", strong: true },
        ]}
        rows={(all ? sessions : sessions.slice(0, shownSessions)).map((session) => {
          const { name, tone } = sessionStanding(session);
          return {
            key: session.id,
            onClick: () => onOpen(session.id),
            cells: [
              <span key="day" className="flex min-w-0 flex-col gap-0.5">
                {shortPlainDay(session.day)}
                <span className="font-normal text-muted-foreground">{meetingTime(session)}</span>
              </span>,
              <Badge key="standing" tone={tone}>
                {name()}
              </Badge>,
            ],
          };
        })}
      />
      {!all && sessions.length > shownSessions && (
        <div className="px-4 pb-4">
          <Button className="pointer-coarse:min-h-11" onClick={() => showAll(true)}>
            {m.deposit_more()}
          </Button>
        </div>
      )}
    </>
  );
}
