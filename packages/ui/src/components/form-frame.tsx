import { m } from "@cendekia/i18n/messages";
import { type ReactNode, useState } from "react";

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "./alert-dialog";
import { Button } from "./button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "./dialog";
import { SheetContent } from "./sheet";

export type Surface = "dialog" | "sheet";

/**
 * The window around a form, with its title and its way out. Closing it with the cross, Escape or a press outside asks
 * first when something was filled in; Batal inside the form already says what it does.
 */
export function FormFrame({
  surface,
  title,
  description,
  wide,
  busy,
  touched,
  className,
  onClose,
  children,
}: {
  surface: Surface;
  title: string;
  description?: string;
  wide?: boolean;
  busy: boolean;
  touched: boolean;
  className?: string;
  onClose: () => void;
  children: ReactNode;
}) {
  const [leaving, setLeaving] = useState(false);
  const inside = (
    <>
      <DialogHeader>
        <DialogTitle>{title}</DialogTitle>
        {description && <DialogDescription>{description}</DialogDescription>}
      </DialogHeader>
      {children}
      {leaving && <DiscardDialog onStay={() => setLeaving(false)} onDiscard={onClose} />}
    </>
  );
  const props = { className, ...(description ? {} : { "aria-describedby": undefined }) };
  return (
    <Dialog
      open
      onOpenChange={(visible) => {
        if (visible || busy) return;
        if (touched) setLeaving(true);
        else onClose();
      }}
    >
      {surface === "sheet" ? (
        <SheetContent width={wide ? "lg" : "md"} {...props}>
          {inside}
        </SheetContent>
      ) : (
        <DialogContent size={wide ? "lg" : "md"} {...props}>
          {inside}
        </DialogContent>
      )}
    </Dialog>
  );
}

function DiscardDialog({ onStay, onDiscard }: { onStay: () => void; onDiscard: () => void }) {
  return (
    <AlertDialog open onOpenChange={(open) => !open && onStay()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.policy_discard_title()}</AlertDialogTitle>
          <AlertDialogDescription>{m.policy_discard_body()}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button>{m.policy_keep_editing()}</Button>
          </AlertDialogCancel>
          <Button variant="danger" onClick={onDiscard}>
            {m.policy_discard()}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
