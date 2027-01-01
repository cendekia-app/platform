import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardFooter } from "@cendekia/ui/components/card";
import { ArrowRightIcon, PrinterIcon } from "@phosphor-icons/react";

import { usePrintReceipt } from "../hooks/use-live-desk";
import { DepositStudent, type DeskPick } from "./student-finder";

function focusOnMount(node: HTMLElement | null) {
  node?.focus();
}

/** The recorded deposit: print the slip for the guardian, then serve the next one. */
export function DepositReceipt({
  deposit,
  student,
  onNext,
}: {
  deposit: CollectiveDeposit;
  student: DeskPick;
  onNext: () => void;
}) {
  const line = deposit.lines?.[0];
  return (
    <Card>
      <CardBody>
        <output className="flex flex-col gap-3">
          <span className="flex flex-wrap items-center justify-between gap-3">
            <DepositStudent
              student={student}
              unplaced={deposit.channel === "teller" && !deposit.classGroupId}
            />
            <Badge tone="success">{m.teller_recorded()}</Badge>
          </span>
          <span className="flex flex-wrap items-center justify-between gap-2">
            <strong className="text-2xl font-semibold tabular">
              {formatRupiah(deposit.total)}
            </strong>
            {line?.status === "pending" && (
              <Badge tone="warning">{m.teller_status_waiting()}</Badge>
            )}
          </span>
          {line?.receiptNumber && (
            <span className="flex flex-wrap items-baseline justify-between gap-x-2 text-sm">
              <span className="text-muted-foreground">{m.teller_receipt_number()}</span>
              <strong className="font-semibold wrap-anywhere tabular">{line.receiptNumber}</strong>
            </span>
          )}
          <span className="text-sm text-muted-foreground">{m.teller_recorded_next()}</span>
        </output>
      </CardBody>
      <CardFooter actions className="flex-col items-stretch">
        <Button
          ref={focusOnMount}
          variant="primary"
          onClick={onNext}
          onKeyDown={(event) => {
            if (event.key === "Enter" && event.repeat) event.preventDefault();
          }}
        >
          {m.teller_next()} <ArrowRightIcon aria-hidden />
        </Button>
        <PrintButton depositId={deposit.id} secondary />
      </CardFooter>
    </Card>
  );
}

/** Printing again never repeats the deposit; the server marks every later copy SALINAN. */
export function PrintButton({ depositId, secondary }: { depositId: string; secondary?: boolean }) {
  const print = usePrintReceipt(depositId);
  return (
    <>
      <Button
        variant={secondary ? "secondary" : "primary"}
        className={secondary ? undefined : "min-h-11"}
        loading={print.isPending}
        onClick={() => print.mutate()}
      >
        <PrinterIcon />
        {m.teller_print()}
      </Button>
      {print.isError && (
        <p role="alert" className="text-sm text-destructive-ink">
          {m.savings_accounts_print_failed()}
        </p>
      )}
    </>
  );
}
