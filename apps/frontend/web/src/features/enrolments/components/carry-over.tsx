import type { Semester } from "@cendekia/api-client/roster";
import { formatDate } from "@cendekia/i18n";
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

import { api } from "../hooks/enrolments-api";

/** Asks once, then carries the whole school into semester 2. Asking again only adds who is still missing. */
export function CarryOver({
  unit,
  term,
  close,
}: {
  unit: string;
  term: Semester;
  close: (placed?: number) => void;
}) {
  const command = useCommand<void, number>({
    send: (key) => api.carryOver(unit, term.id, key),
    done: close,
  });
  return (
    <AlertDialog open onOpenChange={(open) => !open && !command.busy && close()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.roll_next_semester_ask()}</AlertDialogTitle>
          <AlertDialogDescription>
            {m.roll_next_semester_about({ date: formatDate(new Date(term.startsOn)) })}
          </AlertDialogDescription>
          <Failure text={command.failure} />
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button disabled={command.busy}>{m.period_cancel()}</Button>
          </AlertDialogCancel>
          <Button variant="primary" loading={command.busy} onClick={() => command.run()}>
            {m.roll_next_semester()}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
