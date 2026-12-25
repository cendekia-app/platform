import type {
  ExamItem,
  ExamPupil,
  ExamSeat,
  ExamSeatProgress,
  ExamSitting,
} from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { hasKey } from "./question";

export type WorkState = "waiting" | "working" | "finished" | "absent";

/** Where one pupil stands with an exam on screen. */
export function workState({ absent, seat }: { absent: boolean; seat?: ExamSeat }): WorkState {
  if (seat) return seat.over ? "finished" : "working";
  return absent ? "absent" : "waiting";
}

export const workStates: Record<WorkState, { tone: BadgeTone; label: () => string }> = {
  waiting: { tone: "neutral", label: m.exm_state_waiting },
  working: { tone: "info", label: m.exm_state_working },
  finished: { tone: "success", label: m.exm_state_finished },
  absent: { tone: "neutral", label: m.exm_absent },
};

export const isWorking = (pupil: Pick<ExamPupil, "absent" | "seat">) =>
  workState(pupil) === "working";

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
