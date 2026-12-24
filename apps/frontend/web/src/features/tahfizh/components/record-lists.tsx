import type { Deposit, JuzExam } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import type { ReactNode } from "react";

import { shortDay } from "~/lib/day-text";
import { examText, fluencyName, kindName } from "~/lib/memorisation";
import { passageText } from "~/lib/mushaf";

export type Voidable = { kind: "deposit" | "exam"; id: string };

/** What was heard, newest first. A voided record stays readable, with its reason (0061 FR-008). */
export function DepositList({
  items,
  onVoid,
}: {
  items: readonly Deposit[];
  onVoid?: (record: Voidable) => void;
}) {
  if (items.length === 0) return <Nothing>{m.hafalan_none()}</Nothing>;
  return (
    <ul className="divide-y">
      {items.map((deposit) => (
        <Row
          key={deposit.id}
          title={passageText(deposit.first, deposit.last)}
          badge={
            deposit.kind !== "earlier" && (
              <Badge tone={deposit.fluency === "repeat" ? "warning" : "neutral"}>
                {fluencyName[deposit.fluency]()}
              </Badge>
            )
          }
          lines={[kindName[deposit.kind](), shortDay(deposit.heardOn)]}
          record={deposit}
          onVoid={onVoid && (() => onVoid({ kind: "deposit", id: deposit.id }))}
        />
      ))}
    </ul>
  );
}

export function ExamList({
  items,
  onVoid,
}: {
  items: readonly JuzExam[];
  onVoid?: (record: Voidable) => void;
}) {
  if (items.length === 0) return <Nothing>{m.thf_exam_none()}</Nothing>;
  return (
    <ul className="divide-y">
      {items.map((exam) => (
        <Row
          key={exam.id}
          title={examText(exam)}
          badge={
            <Badge tone={exam.passed ? "success" : "warning"}>
              {exam.passed ? m.hafalan_passed() : m.hafalan_failed()}
            </Badge>
          }
          lines={[m.hafalan_mark({ mark: formatNumber(exam.mark) }), shortDay(exam.heldOn)]}
          record={exam}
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
  title,
  badge,
  lines,
  record,
  onVoid,
}: {
  title: string;
  badge: ReactNode;
  lines: string[];
  record: Pick<Deposit, "note" | "staffName" | "voidReason">;
  onVoid?: () => void;
}) {
  const { note, staffName, voidReason } = record;
  return (
    <li className="flex flex-col gap-1 py-3 text-sm">
      <div className="flex items-start justify-between gap-3">
        <span className="font-medium wrap-anywhere tabular">{title}</span>
        {badge}
      </div>
      <span className="text-muted-foreground tabular">
        {[...lines, staffName && m.hafalan_heard_by({ name: staffName })]
          .filter(Boolean)
          .join(", ")}
      </span>
      {note && <p className="wrap-anywhere whitespace-pre-line">{note}</p>}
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
