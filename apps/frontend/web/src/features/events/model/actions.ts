import type {
  CommitteeTask,
  ProgrammeDesk,
  ProgrammeSeat,
  SeatMark,
  TaskProgress,
} from "@cendekia/api-client/events";

export type Grants = Record<
  "create" | "edit" | "cancel" | "approve" | "mark" | "withdraw" | "task" | "book" | "report",
  boolean
>;
export type Action =
  | { kind: "pupil" | "guest" | "approve" | "report" | "cancel"; form: FormData }
  | { kind: "withdraw"; seat: ProgrammeSeat }
  | { kind: "task"; value: TaskProgress }
  | { kind: "mark"; value: SeatMark };

export function available(
  {
    head,
    changed,
    today,
    seats,
    done,
  }: Pick<ProgrammeDesk, "head" | "changed" | "today" | "seats" | "done">,
  can: Grants,
) {
  const draft = head.stage === "draft",
    open = head.stage === "open",
    current = !changed && today <= head.endsOn;
  const remaining = seats.filter((s) => s.status === "waiting").length;
  const complete = !remaining && done.every(Boolean);
  return {
    ...registration(head, can, current, today),
    remaining,
    complete,
    edit: draft && can.edit,
    approve: draft && current && can.approve,
    cancel: (draft || open) && can.cancel,
    task: open && can.task,
    report: open && complete && today >= head.endsOn && can.report,
  };
}
function registration(head: ProgrammeDesk["head"], can: Grants, current: boolean, today: string) {
  const open = head.stage === "open";
  return {
    book: open && current && can.book && head.seats < head.capacity,
    withdraw: open && can.withdraw,
    mark: open && current && today >= head.startsOn && can.mark,
  };
}
export function checklist(tasks: CommitteeTask[], me: string) {
  return tasks
    .map((task, index) => ({ ...task, index, mine: task.staffId === me }))
    .toSorted((a, b) => Number(b.mine) - Number(a.mine));
}
