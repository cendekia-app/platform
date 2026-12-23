import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Button } from "@cendekia/ui/components/button";
import { PaperPlaneTiltIcon } from "@phosphor-icons/react";
import { toast } from "sonner";

import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";
import { useRepositories } from "~/providers/repositories";

import type { SavingsPurpose } from "../model/purpose-repository";

/** Says what switching a purpose off or on means for the people using it, then sends it to the principal. */
export function ChangePurposeDialog({
  unit,
  purpose,
  onClose,
}: {
  unit: string;
  purpose: SavingsPurpose;
  onClose: () => void;
}) {
  const { purposes } = useRepositories();
  const off = purpose.status === "active";
  const write = useCashWrite<SavingsPurpose>(unit, (saved) => {
    toast.success(m.purpose_toast_change(), {
      description: m.purpose_toast_status_desc({ name: saved.name }),
    });
    onClose();
  });
  const { name } = purpose;
  return (
    <AlertDialog open onOpenChange={(open) => !open && !write.busy && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>
            {off ? m.purpose_off_title({ name }) : m.purpose_on_title({ name })}
          </AlertDialogTitle>
          <AlertDialogDescription>
            {off ? m.purpose_off_body() : m.purpose_on_body()}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <CashWriteState write={write} />
        <AlertDialogFooter>
          <Button variant="ghost" disabled={write.busy} onClick={onClose}>
            {m.purpose_dialog_cancel()}
          </Button>
          <Button
            variant="primary"
            loading={write.busy && !write.retry}
            onClick={() =>
              write.send(
                (headers) =>
                  purposes.requestChange(purpose.id, off ? "deactivate" : "reactivate", headers),
                purpose.version,
              )
            }
          >
            <PaperPlaneTiltIcon aria-hidden />
            {m.purpose_dialog_submit()}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
