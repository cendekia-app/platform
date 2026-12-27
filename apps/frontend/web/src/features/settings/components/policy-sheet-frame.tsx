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
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CheckIcon } from "@phosphor-icons/react";
import { type ReactNode, type Ref, useState } from "react";

interface FrameProps {
  title: string;
  /** The verb on the primary button. */
  action: string;
  /** Icon rendered inside the primary button (ui-guide: every primary button carries an icon). */
  actionIcon?: ReactNode;
  /** Input that would be lost on closing. */
  dirty: boolean;
  busy: boolean;
  unknown: string;
  failure: string;
  bodyRef: Ref<HTMLDivElement>;
  submit: () => void;
  close: () => void;
  children: ReactNode;
}

/** One sheet with a docked primary, which asks before it loses input (design principles 2 and 5). */
export function PolicySheetFrame(p: FrameProps) {
  const [asking, setAsking] = useState(false);
  const leave = () => (p.dirty ? setAsking(true) : p.close());

  return (
    <>
      <Sheet
        open
        onOpenChange={(open) => {
          if (!open) leave();
        }}
      >
        <SheetContent>
          <SheetHeader>
            <SheetTitle>{p.title}</SheetTitle>
          </SheetHeader>
          <SheetBody ref={p.bodyRef} className="flex flex-col gap-4">
            {p.children}
            {p.unknown && (
              <p role="alert" className="rounded-md bg-warning-soft p-3 text-sm text-warning-ink">
                {p.unknown}
              </p>
            )}
            {p.failure && (
              <p
                role="alert"
                className="rounded-md bg-destructive-soft p-3 text-sm text-destructive-ink"
              >
                {p.failure}
              </p>
            )}
          </SheetBody>
          <SheetFooter className="flex-col-reverse sm:flex-row">
            <Button
              variant="ghost"
              className="w-full sm:w-auto pointer-coarse:min-h-11"
              onClick={leave}
            >
              {m.settings_cancel()}
            </Button>
            <Button
              variant="primary"
              className="w-full sm:w-auto pointer-coarse:min-h-11"
              loading={p.busy}
              onClick={p.submit}
            >
              {p.actionIcon ?? <CheckIcon aria-hidden />}
              {p.action}
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
      <AlertDialog open={asking} onOpenChange={setAsking}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{m.policy_discard_title()}</AlertDialogTitle>
            <AlertDialogDescription>
              {p.unknown ? m.policy_discard_unknown() : m.policy_discard_body()}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel asChild>
              <Button>{m.policy_keep_editing()}</Button>
            </AlertDialogCancel>
            <AlertDialogAction asChild>
              <Button variant="danger" onClick={p.close}>
                {m.policy_discard()}
              </Button>
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
