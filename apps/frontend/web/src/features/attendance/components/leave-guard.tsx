import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Button } from "@cendekia/ui/components/button";
import { useBlocker } from "@tanstack/react-router";

/**
 * Asks before marks held only in this tab are lost: on a link to another page, on closing the tab, and when this
 * page's own day, class or unit has `moved`.
 */
export function LeaveGuard({
  active,
  moved,
  onStay,
  onLeave,
}: {
  active: boolean;
  moved: boolean;
  onStay: () => void;
  onLeave: () => void;
}) {
  const leaving = useBlocker({
    shouldBlockFn: ({ current, next }) => active && current.pathname !== next.pathname,
    enableBeforeUnload: active,
    withResolver: true,
  });
  const blocked = leaving.status === "blocked";
  return (
    <AlertDialog
      open={blocked || moved}
      onOpenChange={(open) => {
        if (open) return;
        if (blocked) leaving.reset();
        else if (moved) onStay();
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.presence_leave()}</AlertDialogTitle>
          <AlertDialogDescription>{m.presence_leave_hint()}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button>{m.presence_stay()}</Button>
          </AlertDialogCancel>
          <AlertDialogAction
            asChild
            onClick={(event) => {
              // Leaving is not closing: the dialog goes away with the marks it asked about.
              event.preventDefault();
              if (blocked) leaving.proceed();
              else onLeave();
            }}
          >
            <Button variant="danger">{m.presence_leave_go()}</Button>
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
