import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Button } from "@cendekia/ui/components/button";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { changeError } from "~/lib/console-api";

/** Asks once more before a change that is hard to take back, then sends it and says how it went. */
export function ConfirmAction({
  title,
  description,
  confirm,
  tone = "danger",
  send,
  onClose,
}: {
  title: string;
  description: string;
  confirm: string;
  tone?: "danger" | "primary";
  send: () => Promise<unknown>;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const change = useMutation({
    mutationFn: send,
    onSuccess: async () => {
      toast.success(m.prepaid_saved());
      onClose();
      await client.invalidateQueries();
    },
    onError: (error) => toast.error(changeError(error)),
  });
  return (
    <AlertDialog open onOpenChange={(open) => !open && !change.isPending && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{description}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button variant="ghost" disabled={change.isPending}>
              {m.console_cancel()}
            </Button>
          </AlertDialogCancel>
          <Button variant={tone} loading={change.isPending} onClick={() => change.mutate()}>
            {confirm}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
