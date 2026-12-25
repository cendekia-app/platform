import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ArrowDownTrayIcon } from "@heroicons/react/20/solid";
import { useMutation } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";

import { printReceipt } from "../hooks/fees-api";

/** Downloads the numbered receipt the server keeps, never a copy drawn here. */
export function PrintButton({
  unit,
  id,
  number,
  primary,
  children = m.fee_receipt_download(),
}: {
  unit: string;
  id: string;
  number?: string;
  /** The main step of a sheet's footer. */
  primary?: boolean;
  children?: ReactNode;
}) {
  const print = useMutation({
    gcTime: 0,
    mutationFn: () => printReceipt(unit, id, number),
    onError: (error) => toast.error(errorMessage(error)),
  });
  return (
    <Button
      className={primary ? "sm:ml-auto" : undefined}
      variant={primary ? "primary" : "secondary"}
      loading={print.isPending}
      onClick={() => print.mutate()}
    >
      <ArrowDownTrayIcon aria-hidden />
      {children}
    </Button>
  );
}
