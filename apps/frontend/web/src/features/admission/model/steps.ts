import type {
  Intake,
  IntakeSessions,
  SelectionSession,
  SelectionStep,
  SessionBrief,
  SessionChild,
  StepResult,
} from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { shortDay } from "~/lib/day-text";

export type StepKind = SelectionStep["kind"];
type Verdict = NonNullable<StepResult["verdict"]>;

const names: Record<StepKind, () => string> = {
  observation: m.adm_stage_observation,
  written_test: m.adm_stage_written_test,
  child_interview: m.adm_stage_child_interview,
  parent_interview: m.adm_stage_parent_interview,
  quran: m.adm_stage_quran,
  health: m.adm_stage_health,
  placement: m.adm_stage_placement,
};
export const stepKinds = Object.keys(names) as StepKind[];
export const stepName = (kind: StepKind) => names[kind]();
export const stepNames = (steps: readonly SelectionStep[] | undefined) =>
  (steps ?? [])
    .map(({ kind, weight }) =>
      weight ? m.adm_weight_is({ step: stepName(kind), weight }) : stepName(kind),
    )
    .join(", ") || m.adm_steps_none();

/** The steps a wave may really use: no test and no marks for the youngest, and weights only where a score decides. */
export const stepsFor = (
  steps: readonly SelectionStep[],
  { untested, scored }: { untested: boolean; scored: boolean },
): SelectionStep[] =>
  steps
    .filter(({ kind }) => !untested || kind !== "written_test")
    .map(({ kind, weight }) => (scored && !untested && weight ? { kind, weight } : { kind }));

/** Marks of the steps make the score, so nobody writes one down by hand. */
export const scoredBySteps = ({ steps }: Pick<Intake, "steps">) =>
  !!steps?.some(({ weight }) => weight);

const clock = (time: string) => time.replace(":", ".");
export const sessionTime = ({
  day,
  startsAt,
  endsAt,
}: Pick<SessionBrief, "day" | "startsAt" | "endsAt">) =>
  m.adm_session_time({ day: shortDay(day), from: clock(startsAt), to: clock(endsAt) });

export const verdicts: Record<Verdict, () => string> = {
  fits: m.adm_verdict_fits,
  talk: m.adm_verdict_talk,
  unfit: m.adm_verdict_unfit,
};
export function resultOf({ outcome, mark, verdict }: StepResult): {
  text: string;
  tone: BadgeTone;
} {
  if (outcome === "waived") return { text: m.adm_waived(), tone: "neutral" };
  if (outcome === "absent") return { text: m.adm_result_absent(), tone: "warning" };
  if (mark !== undefined)
    return { text: m.adm_result_mark_is({ mark: formatNumber(mark) }), tone: "info" };
  return {
    text: verdict ? verdicts[verdict]() : m.apply_step_done(),
    tone: verdict === "fits" ? "success" : verdict === "unfit" ? "danger" : "warning",
  };
}

export const doneIn = ({ children }: Pick<SelectionSession, "children">) =>
  children.filter(({ result }) => result).length;

/** The next child of a session without a result, after the one just written. */
export const nextOpen = (children: readonly SessionChild[], after: string) => {
  const at = children.findIndex(({ applicationId }) => applicationId === after);
  return [...children.slice(at + 1), ...children.slice(0, at)].find(({ result }) => !result);
};

const settled = ({ result }: SessionChild) => !!result && result.outcome !== "absent";

type Candidate = SessionChild & { fixed: boolean; elsewhere?: SelectionSession };
/** Who may sit in a session: who does, who still needs one, then who has another day. A child with a result stays where it is. */
export function candidates({ items, unplaced }: IntakeSessions, session: SelectionSession) {
  const rows: Candidate[] = [
    ...session.children.map((child) => Object.assign({ fixed: settled(child) }, child)),
    ...(unplaced.find(({ step }) => step === session.step)?.children ?? []).map((child) =>
      Object.assign({ fixed: false }, child),
    ),
    ...items
      .filter((one) => one.step === session.step && one.id !== session.id)
      .flatMap((elsewhere) =>
        elsewhere.children
          .filter((child) => !child.result)
          .map((child) => Object.assign({ fixed: false, elsewhere }, child)),
      ),
  ];
  return rows.filter(
    (row, at) => rows.findIndex((one) => one.applicationId === row.applicationId) === at,
  );
}
