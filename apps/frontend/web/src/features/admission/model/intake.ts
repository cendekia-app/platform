import type {
  Application,
  ApplicationRow,
  ApplicationStatus,
  Intake,
  IntakeDocumentsItem,
  IntakeOrder,
  IntakeStatus,
} from "@cendekia/api-client/admission";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

export type Access = {
  /** Prepare a wave and change it before it opens. */
  prepare: boolean;
  /** Open or close a wave somebody else prepared. */
  publish: boolean;
  /** Register families and follow them up at the counter. */
  register: boolean;
  propose: boolean;
  /** Approve or return a proposal, and turn a family down. */
  decide: boolean;
  enrol: boolean;
  /** Write down what came of a step of the selection. */
  record: boolean;
  /** Families can apply online here (spec 0039). */
  online: boolean;
  /** Open or close the public page. */
  page: boolean;
  /** Read and write the parts about health, income and document numbers. */
  sensitive: { read: boolean; write: boolean };
  /** The schools of the foundation take in each other's pupils (spec 0057). */
  central: boolean;
};

type Label = { label: () => string; tone: BadgeTone };

const waveStates: Record<IntakeStatus, Label> = {
  draft: { label: m.adm_wave_draft, tone: "warning" },
  open: { label: m.adm_wave_open, tone: "success" },
  closed: { label: m.adm_wave_closed, tone: "neutral" },
};

/** An open wave before its first day or after its last takes nobody, so it does not say "Dibuka". */
export function waveState(
  wave: Pick<Intake, "status" | "opensOn" | "takesApplicants">,
  today: string,
): Label {
  if (wave.status !== "open" || wave.takesApplicants) return waveStates[wave.status];
  return today < wave.opensOn
    ? { label: m.adm_wave_soon, tone: "info" }
    : { label: m.adm_wave_over, tone: "neutral" };
}

const states: Record<ApplicationStatus, Label> = {
  registered: { label: m.adm_state_ready, tone: "info" },
  offered: { label: m.adm_state_offered, tone: "warning" },
  reserve: { label: m.adm_state_reserve, tone: "neutral" },
  accepted: { label: m.adm_state_accepted, tone: "success" },
  enrolled: { label: m.adm_state_enrolled, tone: "success" },
  declined: { label: m.adm_state_declined, tone: "neutral" },
  withdrawn: { label: m.adm_state_withdrawn, tone: "neutral" },
  expired: { label: m.adm_state_expired, tone: "neutral" },
};

export function stateOf(row: Pick<ApplicationRow, "status" | "ready" | "reservePlace">): {
  text: string;
  tone: BadgeTone;
} {
  if (row.status === "registered" && !row.ready)
    return { text: m.adm_state_incomplete(), tone: "warning" };
  if (row.status === "reserve" && row.reservePlace)
    return { text: m.adm_state_reserve_at({ place: row.reservePlace }), tone: "neutral" };
  const { label, tone } = states[row.status];
  return { text: label(), tone };
}

/** The name of a status in the history of an application. */
export const pastState = (status: ApplicationStatus) =>
  status === "registered" ? m.adm_state_registered() : states[status].label();

export const orders: Record<IntakeOrder, { label: () => string; hint: () => string }> = {
  registered: { label: m.adm_order_registered, hint: m.adm_order_registered_hint },
  age: { label: m.adm_order_age, hint: m.adm_order_age_hint },
  score: { label: m.adm_order_score, hint: m.adm_order_score_hint },
};

export const languages: Record<NonNullable<Intake["language"]>, () => string> = {
  id: m.adm_language_id,
  en: m.adm_language_en,
};

export type Paper = Exclude<IntakeDocumentsItem, `own_${string}`>;
const papers: Record<Paper, () => string> = {
  birth_certificate: m.adm_doc_birth_certificate,
  family_card: m.adm_doc_family_card,
  guardian_identity: m.adm_doc_guardian_identity,
  report_card: m.adm_doc_report_card,
  graduation_letter: m.adm_doc_graduation_letter,
  photo: m.adm_doc_photo,
  diploma: m.adm_doc_diploma,
  transfer_letter: m.adm_doc_transfer_letter,
  achievement: m.adm_doc_achievement,
  aid_card: m.adm_doc_aid_card,
  immunisation: m.adm_doc_immunisation,
  health_letter: m.adm_doc_health_letter,
  expert_letter: m.adm_doc_expert_letter,
  conduct_letter: m.adm_doc_conduct_letter,
  baptism: m.adm_doc_baptism,
  passport: m.adm_doc_passport,
  stay_permit: m.adm_doc_stay_permit,
};

export const paperKeys = Object.keys(papers) as Paper[];

/** The name of a paper. own_a, own_b and so on are named by the school, in that order. */
export function paperName(key: IntakeDocumentsItem, ownPapers: readonly string[] = []) {
  return key in papers
    ? papers[key as Paper]()
    : (ownPapers[key.charCodeAt(key.length - 1) - "a".charCodeAt(0)] ?? m.adm_doc_other());
}

/** Tracks of one wave share its name, so the track stands beside it. */
export const waveName = ({ name, track }: { name: string; track?: string | undefined }) =>
  track ? `${name}, ${track}` : name;

/** The other tracks of a wave that take seats: the same name, year and grade level. */
export const tracksBeside = (wave: Intake, waves: readonly Intake[] = []) =>
  waves.filter(
    (one) =>
      one.id !== wave.id &&
      one.status !== "draft" &&
      one.name === wave.name &&
      one.schoolYearId === wave.schoolYearId &&
      one.gradeLevelId === wave.gradeLevelId,
  );

/** Seats that may leave a track: free ones, and never the last. */
export const seatsToMove = ({ status, freeSeats, seats }: Intake) =>
  status === "draft" ? 0 : Math.min(freeSeats, seats - 1);

export const day = (iso: string) => formatDate(new Date(iso));

/** What the list may be narrowed to; "ended" gathers everyone who will not come. */
export const filters = {
  all: undefined,
  registered: ["registered"],
  offered: ["offered"],
  reserve: ["reserve"],
  accepted: ["accepted"],
  enrolled: ["enrolled"],
  ended: ["expired", "withdrawn", "declined"],
} as const satisfies Record<string, readonly ApplicationStatus[] | undefined>;
export type Filter = keyof typeof filters;

export function filterOptions({ counts: c }: Intake) {
  const all: [Filter, string, number][] = [
    [
      "all",
      m.adm_filter_all(),
      c.registered +
        c.offered +
        c.reserve +
        c.accepted +
        c.enrolled +
        c.expired +
        c.withdrawn +
        c.declined,
    ],
    ["registered", m.adm_state_registered(), c.registered],
    ["offered", m.adm_state_offered(), c.offered],
    ["reserve", m.adm_state_reserve(), c.reserve],
    ["accepted", m.adm_state_accepted(), c.accepted],
    ["enrolled", m.adm_state_enrolled(), c.enrolled],
    ["ended", m.adm_filter_ended(), c.expired + c.withdrawn + c.declined],
  ];
  return all.map(([value, label, count]) => ({ value, label, hint: formatNumber(count) }));
}

export type Move = "open" | "decide" | "propose" | "offer" | "enrol";
/** One thing the wave waits for. `move` is there when this person may do it now. */
export type Task = { key: Move; text: string; note?: string; move?: string };

/** What the wave waits for, in the order it should happen. The server checks each move again. */
export function tasksOf(wave: Intake, can: Access): Task[] {
  const { counts, freeSeats } = wave;
  if (wave.status === "draft")
    return [
      can.publish && !wave.made.you
        ? { key: "open", text: m.adm_task_open(), move: m.adm_open() }
        : { key: "open", text: m.adm_task_open_wait(), note: m.adm_task_open_wait_note() },
    ];
  const tasks: Task[] = [];
  if (wave.waitingSelection)
    tasks.push(
      can.decide
        ? { key: "decide", text: m.adm_task_decide(), move: m.adm_review() }
        : { key: "decide", text: m.adm_task_decide_wait(), move: m.adm_look() },
    );
  else if (counts.ready > 0) {
    const text = m.adm_task_ready({ count: formatNumber(counts.ready) });
    // An order that compares everyone needs everyone, so it waits for the last day.
    const early = wave.order !== "registered" && wave.takesApplicants;
    if (early)
      tasks.push({ key: "propose", text, note: m.adm_task_early({ date: day(wave.endsOn) }) });
    else if (can.propose) tasks.push({ key: "propose", text, move: m.adm_propose() });
    else tasks.push({ key: "propose", text, note: m.adm_task_propose_wait() });
  }
  if (freeSeats > 0 && counts.reserve > 0) {
    const text = m.adm_task_offer({
      seats: formatNumber(freeSeats),
      count: formatNumber(counts.reserve),
    });
    tasks.push(can.register ? { key: "offer", text, move: m.adm_offer() } : { key: "offer", text });
  }
  if (counts.accepted > 0) {
    const text = m.adm_task_enrol({ count: formatNumber(counts.accepted) });
    tasks.push(can.enrol ? { key: "enrol", text, move: m.adm_enrol() } : { key: "enrol", text });
  }
  return tasks;
}

/** What a proposal would do now: reserves of earlier decisions go first for every free seat (FR-005). */
export function forecast({ freeSeats, counts }: Pick<Intake, "freeSeats" | "counts">) {
  const seats = Math.max(0, freeSeats - counts.reserve);
  const offered = Math.min(seats, counts.ready);
  return { offered, reserve: counts.ready - offered };
}

/** What this person may do with one application as it stands. */
export function movesOf(row: Pick<Application, "status" | "erased">, can: Access) {
  const { status } = row;
  if (row.erased)
    return {
      edit: false,
      answers: false,
      accept: false,
      reRegister: false,
      withdraw: false,
      decline: false,
    };
  return {
    edit: can.register && status === "registered",
    /** The form may still be filled in while the family may still come. */
    answers:
      can.register && ["registered", "offered", "reserve", "accepted"].some((s) => s === status),
    accept: can.register && status === "offered",
    /** The later papers and statements, between the seat and the student list. */
    reRegister: can.register && status === "accepted",
    withdraw:
      can.register && ["registered", "offered", "reserve", "accepted"].some((s) => s === status),
    decline: can.decide && (status === "registered" || status === "reserve"),
  };
}

/** Moves one entry of a list up or down by one place. */
export function shifted<T>(list: readonly T[], from: number, by: 1 | -1): T[] {
  const to = from + by;
  const next = [...list];
  const [item] = next.splice(from, 1);
  if (item === undefined || to < 0 || to >= list.length) return [...list];
  next.splice(to, 0, item);
  return next;
}
