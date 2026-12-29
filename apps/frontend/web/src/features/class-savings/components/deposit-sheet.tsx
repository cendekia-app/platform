import { formatCalendarDay, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { ErrorState } from "@cendekia/ui/components/error-state";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Tag } from "@cendekia/ui/components/tag";
import { PencilSimpleIcon, PrinterIcon } from "@phosphor-icons/react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { DiscardDialog } from "~/components/desk/discard-dialog";

import {
  canCorrect as correctable,
  type DepositEntry,
  type DepositHistoryRepository,
  type DepositLine,
  standingOf,
  worthOf,
} from "../model/deposit-history";
import { CorrectionForm, useCorrectionForm } from "./correction-form";
import { channelText, lineMeta } from "./correction-status";

type Props = {
  unit: string;
  deposit: DepositEntry;
  repository: DepositHistoryRepository;
  canCorrect: boolean;
  onClose: () => void;
};

/** One deposit: every student in it, its receipts, and a correction for a line that is wrong. */
export function DepositSheet(props: Props) {
  const { unit, deposit, repository, onClose } = props;
  const [line, setLine] = useState<DepositLine | null>(null);
  const [leaving, setLeaving] = useState<"back" | "close" | null>(null);
  const form = useCorrectionForm(unit, repository, line);
  const print = useMutation({ mutationFn: () => repository.print(deposit) });

  const leave = (to: "back" | "close") => {
    form.reset();
    setLeaving(null);
    if (to === "close") onClose();
    else setLine(null);
  };
  const ask = (to: "back" | "close") => {
    if (form.write.busy) return;
    if (form.dirty) setLeaving(to);
    else leave(to);
  };
  return (
    <Sheet open onOpenChange={(open) => !open && ask("close")}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{line ? m.correction_form_title() : m.correction_deposit_title()}</SheetTitle>
          <SheetDescription>
            {line
              ? m.correction_form_desc()
              : [
                  deposit.day && formatCalendarDay(deposit.day),
                  deposit.className && m.cs_class({ group: deposit.className }),
                  deposit.channel && channelText(deposit.channel),
                ]
                  .filter(Boolean)
                  .join(", ")}
          </SheetDescription>
        </SheetHeader>
        <SheetBody>
          {line ? (
            <CorrectionForm line={line} form={form} />
          ) : (
            <Lines {...props} onCorrect={setLine} />
          )}
          {print.isError && !line && (
            <p role="alert" className="mt-3 text-sm text-destructive-ink">
              {m.deposit_receipt_unavailable()}
            </p>
          )}
        </SheetBody>
        <SheetFooter>
          {!line && (
            <Button className="sm:ml-auto" loading={print.isPending} onClick={() => print.mutate()}>
              <PrinterIcon aria-hidden />
              {m.deposit_receipt_print()}
            </Button>
          )}
          {line && !form.saved && (
            <>
              <Button variant="ghost" disabled={form.write.busy} onClick={() => ask("back")}>
                {m.correction_back()}
              </Button>
              <Button
                variant="primary"
                className="sm:ml-auto"
                loading={form.write.busy && !form.write.retry}
                onClick={form.submit}
              >
                {m.correction_submit()}
              </Button>
            </>
          )}
          {line && form.saved && (
            <Button variant="primary" className="sm:ml-auto" onClick={() => leave("back")}>
              {m.withdrawal_done_close()}
            </Button>
          )}
        </SheetFooter>
      </SheetContent>
      <DiscardDialog
        body={m.correction_discard()}
        open={leaving !== null}
        onOpenChange={(open) => !open && setLeaving(null)}
        onDiscard={() => leaving && leave(leaving)}
      />
    </Sheet>
  );
}

function Lines({
  unit,
  deposit,
  repository,
  canCorrect,
  onCorrect,
}: Props & { onCorrect: (line: DepositLine) => void }) {
  const lines = useQuery({
    queryKey: ["cash", unit, "deposit-lines", deposit.id],
    queryFn: () => repository.lines(unit, deposit),
  });
  if (lines.isPending) {
    return (
      <SkeletonGroup className="flex flex-col gap-3">
        <Skeleton className="h-12" />
        <Skeleton className="h-12" />
        <Skeleton className="h-12" />
      </SkeletonGroup>
    );
  }
  if (lines.isError) return <ErrorState onRetry={() => void lines.refetch()} />;
  return (
    <>
      <p className="flex items-baseline justify-between gap-3 rounded-lg bg-subtle p-4 text-sm">
        <span className="text-muted-foreground">{m.cs_savers({ count: deposit.savers })}</span>
        <span className="text-lg font-semibold tabular">
          {formatRupiah(standingOf(lines.data).standing)}
        </span>
      </p>
      <ul className="mt-2 divide-y text-sm">
        {lines.data.map((line) => (
          <li key={line.id} className="flex items-center gap-3 py-3">
            <span className="min-w-0 flex-1">
              <span className="block font-medium">{line.student ?? line.receiptNumber}</span>
              <span className="mt-1 flex flex-wrap items-center gap-1">
                {line.student && <Tag>{line.receiptNumber}</Tag>}
                <Badge tone={lineMeta[line.status].tone}>{lineMeta[line.status].label()}</Badge>
              </span>
            </span>
            <span className="flex shrink-0 flex-col items-end gap-1">
              {worthOf(line) !== line.amount && (
                <span className="text-xs text-muted-foreground tabular line-through">
                  <span className="sr-only">{m.approval_before()} </span>
                  {formatRupiah(line.amount)}
                </span>
              )}
              <span className="font-semibold tabular">{formatRupiah(worthOf(line))}</span>
            </span>
            {canCorrect && correctable(line) && (
              <Button
                size="sm"
                className="pointer-coarse:min-h-11"
                aria-label={m.correction_line_action({ name: line.student ?? line.receiptNumber })}
                onClick={() => onCorrect(line)}
              >
                <PencilSimpleIcon aria-hidden />
                <span className="max-sm:sr-only">{m.correction_action()}</span>
              </Button>
            )}
          </li>
        ))}
      </ul>
    </>
  );
}
