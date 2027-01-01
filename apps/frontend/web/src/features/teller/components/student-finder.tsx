import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Tag } from "@cendekia/ui/components/tag";
import { useEffect, useRef } from "react";

import { errorMessage } from "~/api/errors";
import { PupilFinder } from "~/components/desk/pupil-finder";

import { useScanCard } from "../hooks/use-live-desk";
import type { DeskStudent } from "../model/teller-deposit-repository";
import { tellerProblemOf } from "../model/teller-problem";

/** Who the desk serves: a student found by name, or the owner of a scanned card (with the card's UUID). */
export type DeskPick = DeskStudent & { cardId?: string };

/** Keep the full name and class visible before and after the cash is recorded. */
export function DepositStudent({
  student,
  unplaced = false,
}: {
  student: DeskPick;
  unplaced?: boolean;
}) {
  return (
    <span className="flex min-w-0 items-center gap-3">
      <Avatar aria-hidden name={student.studentName} size="lg" />
      <span className="flex min-w-0 flex-col items-start gap-1">
        <strong className="text-md font-semibold wrap-anywhere">{student.studentName}</strong>
        {unplaced ? (
          <Tag>{m.teller_no_class()}</Tag>
        ) : (
          student.className && (
            <Tag>
              {m.teller_group()} <span>{student.className}</span>
            </Tag>
          )
        )}
      </span>
    </span>
  );
}

const asideOf = ({ status, balance }: DeskStudent) =>
  status === "active" ? (
    <span className="text-sm text-muted-foreground tabular">{formatRupiah(balance)}</span>
  ) : (
    <Tag>{status === "closed" ? m.teller_closed() : m.teller_frozen()}</Tag>
  );

export function StudentFinder({
  students,
  onPick,
}: {
  students: DeskStudent[];
  onPick: (student: DeskPick) => void;
}) {
  const field = useRef<Pick<HTMLInputElement, "focus">>(null);
  // The desk serves a queue: every new student starts with typing or a card reader, never with a click.
  useEffect(() => field.current?.focus(), []);
  const scan = useScanCard();
  const studentOf = (id: string) => students.find((student) => student.accountId === id);

  async function serve(code: string) {
    try {
      const card = await scan.mutateAsync(code);
      if (!card) return m.teller_card_unknown();
      // A blocked card is told here, before any deposit is tried: the balance stays safe.
      if (card.blocked) return m.teller_card_is_blocked();
      const { blocked: _, ...student } = card;
      onPick({ ...student, className: studentOf(card.accountId)?.className ?? null });
      return undefined;
    } catch (error) {
      return tellerProblemOf(error) ?? errorMessage(error);
    }
  }

  return (
    <PupilFinder
      ref={field}
      pupils={students.map((student) => ({
        key: student.accountId,
        name: student.studentName,
        className: student.className,
        closed: student.status === "closed",
        aside: asideOf(student),
      }))}
      onPick={(id) => {
        const student = studentOf(id);
        if (student) onPick(student);
      }}
      onCard={serve}
    />
  );
}
