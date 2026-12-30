import { m } from "@cendekia/i18n/messages";
import { XIcon } from "@phosphor-icons/react";
import { cva, type VariantProps } from "class-variance-authority";
import { Dialog as DialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { FocusOpener, useFocusReturn } from "../lib/focus-return";
import { cn } from "../lib/utils";

/** A modal window for short forms and confirmations; traps focus, closes on Escape. */
export const Dialog = DialogPrimitive.Root;

/** The control that opens a Dialog or Sheet; use `asChild` with a Button. */
export const DialogTrigger = DialogPrimitive.Trigger;

/** Closes the surrounding Dialog or Sheet; use `asChild` with a Button in the footer. */
export const DialogClose = DialogPrimitive.Close;

/** The dimmed backdrop behind a Dialog, AlertDialog or Sheet; shared so all three dim the page alike. */
export const dialogOverlayVariants = cva(
  "fixed inset-0 z-50 bg-overlay backdrop-blur-xs data-[state=closed]:animate-out data-[state=closed]:duration-100 data-[state=closed]:fade-out-0 data-[state=open]:animate-in data-[state=open]:duration-200 data-[state=open]:fade-in-0",
);

/** The dimmed backdrop behind a Dialog or Sheet. */
export function DialogOverlay({
  className,
  ...props
}: ComponentProps<typeof DialogPrimitive.Overlay>) {
  return (
    <DialogPrimitive.Overlay
      data-slot="dialog-overlay"
      className={cn(dialogOverlayVariants(), className)}
      {...props}
    />
  );
}

/** Places a dialog window: centred on wider screens, at the bottom on phones. Shared with AlertDialog. */
export function DialogPositioner({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      className={cn(
        "pointer-events-none fixed inset-0 z-50 flex items-end justify-center p-2 sm:items-center sm:p-4",
        className,
      )}
      {...props}
    />
  );
}

/** The centred window shared by Dialog and AlertDialog. */
export const dialogContentVariants = cva(
  "pointer-events-auto flex max-h-full w-full flex-col overflow-hidden rounded-2xl bg-popover text-popover-foreground shadow-overlay ease-out-quint outline-none data-[state=closed]:animate-out data-[state=closed]:duration-100 data-[state=closed]:fade-out-0 data-[state=closed]:zoom-out-98 data-[state=open]:animate-in data-[state=open]:duration-200 data-[state=open]:fade-in-0 data-[state=open]:slide-in-from-bottom-2 data-[state=open]:zoom-in-97",
  {
    variants: {
      size: {
        sm: "max-w-sm",
        md: "max-w-md",
        lg: "max-w-xl",
        /** The whole screen, for one step handed to someone else on this device. */
        full: "fixed inset-0 h-dvh max-w-none items-center justify-center overflow-y-auto rounded-none p-6 **:data-[slot=dialog-description]:text-base **:data-[slot=dialog-title]:text-xl **:data-[slot=dialog-title]:text-balance **:data-[slot=dialog-title]:outline-none",
      },
    },
    defaultVariants: { size: "md" },
  },
);

type DialogContentProps = ComponentProps<typeof DialogPrimitive.Content> &
  VariantProps<typeof dialogContentVariants>;

/**
 * The dialog window: centred on wider screens, at the bottom on phones. Holds a DialogHeader, a DialogBody and an
 * optional DialogFooter.
 */
export function DialogContent({
  className,
  size,
  onOpenAutoFocus,
  onCloseAutoFocus,
  onInteractOutside,
  ...props
}: DialogContentProps) {
  const focusReturn = useFocusReturn();
  return (
    <DialogPrimitive.Portal>
      <FocusOpener focusReturn={focusReturn} />
      <DialogOverlay />
      <DialogPositioner>
        <DialogPrimitive.Content
          data-slot="dialog-content"
          className={cn(dialogContentVariants({ size }), className)}
          onOpenAutoFocus={(event) => {
            focusReturn.onOpenAutoFocus();
            onOpenAutoFocus?.(event);
          }}
          onCloseAutoFocus={(event) => {
            onCloseAutoFocus?.(event);
            if (!event.defaultPrevented) focusReturn.onCloseAutoFocus(event);
          }}
          onInteractOutside={(event) => {
            onInteractOutside?.(event);
            if (!event.defaultPrevented) focusReturn.onInteractOutside();
          }}
          {...props}
        ></DialogPrimitive.Content>
      </DialogPositioner>
    </DialogPrimitive.Portal>
  );
}

/** The title row of a Dialog or Sheet, with the close button on the right, named in the person's language. */
export function DialogHeader({ className, children, ...props }: ComponentProps<"header">) {
  return (
    <header
      data-slot="dialog-header"
      className={cn("flex items-start gap-3 border-b px-6 py-4", className)}
      {...props}
    >
      <div className="flex min-w-0 flex-1 flex-col gap-1">{children}</div>
      <DialogPrimitive.Close
        aria-label={m.dialog_close()}
        className="-mt-1 -mr-2 grid size-11 shrink-0 place-items-center rounded-sm text-muted-foreground transition-colors outline-none hover:bg-muted hover:text-foreground focus-visible:shadow-focus pointer-fine:size-9"
      >
        <XIcon className="size-4" aria-hidden />
      </DialogPrimitive.Close>
    </header>
  );
}

/** Names the Dialog or Sheet for screen readers and on screen. */
export function DialogTitle({ className, ...props }: ComponentProps<typeof DialogPrimitive.Title>) {
  return (
    <DialogPrimitive.Title
      data-slot="dialog-title"
      className={cn("text-md font-semibold tracking-snug text-foreground", className)}
      {...props}
    />
  );
}

/** One short line under the title; screen readers read it when the dialog opens. */
export function DialogDescription({
  className,
  ...props
}: ComponentProps<typeof DialogPrimitive.Description>) {
  return (
    <DialogPrimitive.Description
      data-slot="dialog-description"
      className={cn("text-sm text-muted-foreground", className)}
      {...props}
    />
  );
}

/**
 * The padded content of a Dialog or Sheet; scrolls when it is taller than the window. `relative` keeps the hidden inputs
 * of checkboxes inside it: they would otherwise make the panel itself scroll and lift its footer.
 */
export function DialogBody({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      data-slot="dialog-body"
      className={cn("relative min-h-0 flex-1 overflow-y-auto p-6", className)}
      {...props}
    />
  );
}

/** The action bar of a Dialog or Sheet; the primary action sits last. */
export function DialogFooter({ className, ...props }: ComponentProps<"footer">) {
  return (
    <footer
      data-slot="dialog-footer"
      className={cn(
        "flex flex-col-reverse gap-2 border-t bg-subtle px-6 py-4 sm:flex-row sm:flex-wrap sm:items-center sm:justify-end",
        className,
      )}
      {...props}
    />
  );
}
