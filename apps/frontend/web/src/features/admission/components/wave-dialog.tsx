import type { Intake } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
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

import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { admissionApi } from "../hooks/admission-api";
import { day, waveName } from "../model/intake";

/** The principal opens a wave, or ends its registration early. */
export function WaveDialog({
  unit,
  wave,
  kind,
  onSaved,
  onClose,
}: {
  unit: string;
  wave: Intake;
  kind: "open" | "close";
  onSaved: (wave: Intake) => void;
  onClose: () => void;
}) {
  const name = waveName(wave);
  const opening = kind === "open";
  const command = useCommand<void, Intake>({
    send: () => (opening ? admissionApi.open(unit, wave) : admissionApi.close(unit, wave)),
    done: onSaved,
  });
  return (
    <AlertDialog open onOpenChange={(open) => !open && !command.busy && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>
            {opening ? m.adm_open_ask({ name }) : m.adm_close_ask({ name })}
          </AlertDialogTitle>
          <AlertDialogDescription>
            {opening
              ? m.adm_open_about({
                  seats: formatNumber(wave.seats),
                  from: day(wave.opensOn),
                  to: day(wave.endsOn),
                })
              : m.adm_close_about()}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <Failure text={command.failure} />
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button disabled={command.busy}>{m.period_cancel()}</Button>
          </AlertDialogCancel>
          <Button variant="primary" loading={command.busy} onClick={() => command.run()}>
            {opening ? m.adm_open() : m.adm_close()}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
