import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { ArrowRightIcon, PrinterIcon } from "@phosphor-icons/react";

import { MoneyResult } from "~/components/flow/money-result";

import { usePrintReceipt } from "../hooks/use-live-desk";

function focusOnMount(node: HTMLElement | null) {
  node?.focus();
}

/** The recorded deposit: print the slip for the guardian, then serve the next one. */
export function DepositReceipt({
  deposit,
  studentName,
  onNext,
}: {
  deposit: CollectiveDeposit;
  studentName: string;
  onNext: () => void;
}) {
  return (
    <Card className="p-5">
      <MoneyResult
        title={m.teller_recorded()}
        who={studentName}
        amount={deposit.total}
        receiptLabel={m.teller_receipt_number()}
        receiptNumber={deposit.lines?.[0]?.receiptNumber ?? null}
        next={m.teller_recorded_next()}
        actions={
          <div className="mx-auto flex w-full max-w-sm flex-col gap-2">
            <PrintButton depositId={deposit.id} focus />
            <Button onClick={onNext}>
              <ArrowRightIcon />
              {m.teller_next()}
            </Button>
          </div>
        }
      />
    </Card>
  );
}

/** Printing again never repeats the deposit; the server marks every later copy SALINAN. */
export function PrintButton({ depositId, focus }: { depositId: string; focus?: boolean }) {
  const print = usePrintReceipt(depositId);
  return (
    <>
      <Button
        variant="primary"
        ref={focus ? focusOnMount : undefined}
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
