import type {
  ExamItem,
  ExamPupil,
  ExamSeat,
  ExamSeatEvent,
  ExamSeatProgress,
  ExamSitting,
} from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { hasKey } from "./question";

export type WorkState = "waiting" | "working" | "held" | "finished" | "absent";

/** Where one pupil stands with an exam on screen. */
export function workState({ absent, seat }: { absent: boolean; seat?: ExamSeat }): WorkState {
  if (seat) return seat.over ? "finished" : seat.heldAt ? "held" : "working";
  return absent ? "absent" : "waiting";
}

export const workStates: Record<WorkState, { tone: BadgeTone; label: () => string }> = {
  waiting: { tone: "neutral", label: m.exm_state_waiting },
  working: { tone: "info", label: m.exm_state_working },
  held: { tone: "warning", label: m.exm_state_held },
  finished: { tone: "success", label: m.exm_state_finished },
  absent: { tone: "neutral", label: m.exm_absent },
};

export const isWorking = ({ seat }: Pick<ExamPupil, "seat">) => seat?.over === false;

/** When the pupil handed in, or when their time ends. */
export const endOf = ({ finishedAt, endsAt }: ExamSeat) => finishedAt ?? endsAt;

export const answeredText = ({ answered }: ExamSeatProgress, questions: number) =>
  m.exm_answered_of({ count: formatNumber(answered), total: formatNumber(questions) });

export const awayText = ({ away }: ExamSeat) =>
  away ? m.exm_away_times({ count: formatNumber(away) }) : m.exm_away_never();

/** An answer given on screen stays as it is; a teacher adds only the points of texts, once the pupil finished. */
export const canType = ({ question }: ExamItem, { seat }: Pick<ExamPupil, "seat">) =>
  !seat || (seat.over && !hasKey(question.kind));

/** The questions a teacher reads, with the pupils who wrote something. */
export const textItems = ({ paper, items: pupils }: ExamSitting) =>
  paper.items
    .filter(({ question }) => !hasKey(question.kind))
    .map((item) => ({
      item,
      written: pupils.flatMap((pupil) => {
        const text = pupil.texts.find(({ number }) => number === item.number)?.text;
        return pupil.seat?.over && text ? { pupil, text } : [];
      }),
    }));

/** Locked pupils wait for the teacher, so they come first; then whoever something was noted about. */
export const byNeed = (pupils: readonly ExamSeatProgress[]) => {
  const need = (pupil: ExamSeatProgress) =>
    workState(pupil) === "held" ? 2 : pupil.seat && signalsOf(pupil.seat) > 0 ? 1 : 0;
  return pupils.toSorted((a, b) => need(b) - need(a));
};

export const signalsOf = ({ away, signals }: ExamSeat) => away + signals;

const events: Record<ExamSeatEvent["kind"], () => string> = {
  left: m.exm_event_left,
  windowed: m.exm_event_windowed,
  copied: m.exm_event_copied,
  pasted: m.exm_event_pasted,
  inserted: m.exm_event_inserted,
  screens: m.exm_event_screens,
  moved: m.exm_event_moved,
  held: m.exm_event_held,
  released: m.exm_event_released,
};

export const eventText = ({ kind, seconds }: ExamSeatEvent) =>
  seconds
    ? m.exm_event_for({ event: events[kind](), seconds: formatNumber(seconds) })
    : events[kind]();
