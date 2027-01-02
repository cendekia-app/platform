import type { Deposit, ReadingBook, TahfizhExam } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { createContext, useContext, type ReactNode } from "react";

import { SyahadahButton } from "~/components/documents/syahadah";
import { shortDay } from "~/lib/day-text";
import { examText, fluencyName, heardText, kindName } from "~/lib/memorisation";
import { useRepositories } from "~/providers/repositories";

export type Voidable = { kind: "deposit" | "exam"; id: string };
export const PrincipalUnit = createContext<string | null>(null);

/** What was heard, newest first. A voided record stays readable, with its reason (0061 FR-008). */
export function DepositList({
  items,
  books,
  onVoid,
}: {
  items: readonly Deposit[];
  books: readonly ReadingBook[];
  onVoid?: (record: Voidable) => void;
}) {
  if (items.length === 0) return <Nothing>{m.hafalan_none()}</Nothing>;
  return (
    <ul className="divide-y">
      {items.map((deposit) => (
        <Row
          key={deposit.id}
          title={heardText(deposit, books)}
          badge={
            deposit.kind !== "earlier" && (
              <Badge tone={deposit.fluency === "repeat" ? "warning" : "neutral"}>
                {fluencyName[deposit.fluency]()}
              </Badge>
            )
          }
          lines={[
            kindName[deposit.kind](),
            shortDay(deposit.heardOn),
            deposit.staffName && m.hafalan_heard_by({ name: deposit.staffName }),
          ]}
          record={deposit}
          onVoid={onVoid && (() => onVoid({ kind: "deposit", id: deposit.id }))}
        />
      ))}
    </ul>
  );
}

export function ExamList({
  items,
  books,
  onVoid,
}: {
  items: readonly TahfizhExam[];
  books: readonly ReadingBook[];
  onVoid?: (record: Voidable) => void;
}) {
  const unit = useContext(PrincipalUnit);
  const { syahadah } = useRepositories();
  if (items.length === 0) return <Nothing>{m.thf_exam_none()}</Nothing>;
  return (
    <ul className="divide-y">
      {items.map((exam) => (
        <Row
          key={exam.id}
          title={examText(exam, books)}
          badge={
            <Badge tone={exam.passed ? "success" : "warning"}>
              {exam.passed ? m.hafalan_passed() : m.hafalan_failed()}
            </Badge>
          }
          lines={[
            shortDay(exam.heldOn),
            m.hafalan_mark({ mark: formatNumber(exam.mark) }),
            exam.staffName && m.thf_recorded_by({ name: exam.staffName }),
          ]}
          record={exam}
          certificate={
            unit &&
            exam.passed &&
            !exam.voidReason && (
              <SyahadahButton
                read={() => syahadah.review(unit, exam.id)}
                issue={(review, key) => syahadah.issue(unit, exam.id, review, key)}
                cancel={(id, reason, key) => syahadah.cancel(unit, id, reason, key)}
              />
            )
          }
          onVoid={onVoid && (() => onVoid({ kind: "exam", id: exam.id }))}
        />
      ))}
    </ul>
  );
}

const Nothing = ({ children }: { children: string }) => (
  <p className="text-sm text-muted-foreground">{children}</p>
);

function Row({
  certificate,
  title,
  badge,
  lines,
  record,
  onVoid,
}: {
  title: string;
  certificate?: ReactNode;
  badge: ReactNode;
  lines: (string | undefined)[];
  record: Pick<Deposit, "note" | "voidReason">;
  onVoid?: () => void;
}) {
  const { note, voidReason } = record;
  return (
    <li className="flex flex-col gap-1 py-3 text-sm">
      <div className="flex items-start justify-between gap-3">
        <span className="font-medium wrap-anywhere tabular">{title}</span>
        {badge}
      </div>
      <span className="text-muted-foreground tabular">{lines.filter(Boolean).join(", ")}</span>
      {note && <p className="wrap-anywhere whitespace-pre-line">{note}</p>}
      {certificate}
      {voidReason ? (
        <p className="text-destructive-ink">{m.thf_voided_line({ reason: voidReason })}</p>
      ) : (
        onVoid && (
          <Button
            variant="ghost"
            className="-ml-3 self-start pointer-coarse:min-h-11"
            aria-label={`${m.thf_void()} ${title}`}
            onClick={onVoid}
          >
            {m.thf_void()}
          </Button>
        )
      )}
    </li>
  );
}
