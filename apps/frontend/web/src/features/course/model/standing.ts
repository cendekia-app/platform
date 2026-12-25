import type {
  CourseAgendaItem,
  CourseCohort,
  CourseLearner,
  CourseProgramme,
  CourseSession,
} from "@cendekia/api-client/course";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { isEquivalency } from "~/lib/course";

type Standing = { name: () => string; tone: BadgeTone };

const cohortStandings = {
  coming: { name: m.crs_cohort_coming, tone: "neutral" },
  running: { name: m.crs_cohort_running, tone: "success" },
  ended: { name: m.crs_cohort_ended, tone: "neutral" },
} satisfies Record<string, Standing>;

export function cohortStanding(
  { starts, ends }: Pick<CourseCohort, "starts" | "ends">,
  today: string,
): Standing {
  if (starts > today) return cohortStandings.coming;
  return cohortStandings[ends && ends < today ? "ended" : "running"];
}

/** The certificate that counts; a cancelled one does not. */
const validCertificate = ({ certificates }: Pick<CourseLearner, "certificates">) =>
  certificates.find(({ cancelReason }) => cancelReason === undefined);

/** The office may issue a certificate now (0065 FR-012, BR-003). The server decides again. */
export const isReady = (learner: CourseLearner, { kind }: Pick<CourseProgramme, "kind">) =>
  learner.attendedEnough && learner.passedAll && !isEquivalency(kind) && !validCertificate(learner);

/** `left` is the first day somebody is no longer in the group. */
export const hasLeft = ({ left }: Pick<CourseLearner, "left">, today: string) =>
  left !== undefined && left <= today;

export function learnerStanding(
  learner: CourseLearner,
  programme: Pick<CourseProgramme, "kind">,
  today: string,
): Standing {
  if (validCertificate(learner)) return { name: m.crs_certified, tone: "success" };
  if (isReady(learner, programme)) return { name: m.crs_ready, tone: "warning" };
  if (hasLeft(learner, today)) return { name: m.crs_left, tone: "neutral" };
  if (learner.joined > today) return { name: m.crs_cohort_coming, tone: "neutral" };
  return learner.passedAll && learner.attendedEnough
    ? { name: m.crs_done, tone: "success" }
    : { name: m.crs_learning, tone: "info" };
}

export function sessionStanding(session: CourseSession): Standing {
  if (session.cancelReason !== undefined) return { name: m.crs_cancelled, tone: "neutral" };
  if (session.needsAttendance) return { name: m.crs_needs_attendance, tone: "warning" };
  return session.recorded
    ? { name: m.crs_recorded, tone: "success" }
    : { name: m.crs_planned, tone: "info" };
}

/** What a tutor does first: attendance that is missing, then today, then the coming days. */
export function agendaOf(items: readonly CourseAgendaItem[], today: string) {
  const live = items.filter(({ cancelReason }) => cancelReason === undefined);
  const due = live.filter(({ needsAttendance }) => needsAttendance);
  const rest = live.filter(({ needsAttendance }) => !needsAttendance);
  return {
    due,
    today: rest.filter(({ day }) => day === today),
    coming: rest.filter(({ day }) => day > today),
  };
}

/** The next sessions first, then the last ones, newest first. */
export function sessionsInOrder(sessions: readonly CourseSession[], today: string) {
  const open = ({ day, needsAttendance }: CourseSession) => day >= today || needsAttendance;
  return [
    ...sessions.filter((session) => open(session)),
    ...sessions.filter((session) => !open(session)).toReversed(),
  ];
}
