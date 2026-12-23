import { CheckCircleIcon, InfoIcon, WarningIcon, XCircleIcon } from "@phosphor-icons/react";
import { Toaster as Sonner, type ToasterProps } from "sonner";

/** Toasts (sonner): a quiet popover card, coloured only by its icon. Never the only place an error appears. */
export function Toaster({ toastOptions, ...props }: ToasterProps) {
  return (
    <Sonner
      position="bottom-right"
      gap={8}
      offset={16}
      visibleToasts={3}
      icons={{
        success: <CheckCircleIcon className="size-5 text-success" aria-hidden />,
        error: <XCircleIcon className="size-5 text-destructive" aria-hidden />,
        warning: <WarningIcon className="size-5 text-warning" aria-hidden />,
        info: <InfoIcon className="size-5 text-primary" aria-hidden />,
      }}
      toastOptions={{
        unstyled: true,
        ...toastOptions,
        classNames: {
          // unstyled drops Sonner's rule that hides a collapsed card's children, so an older, longer card would show
          // through behind the front one. A card that holds focus keeps its content visible.
          toast:
            "flex w-full items-start gap-3 rounded-md bg-popover p-4 font-sans text-sm text-popover-foreground shadow-pop sm:w-sm *:transition-opacity data-[expanded=false]:data-[front=false]:not-focus-within:*:opacity-0",
          content: "flex min-w-0 flex-1 flex-col gap-1",
          title: "font-semibold text-foreground",
          description: "text-sm text-muted-foreground",
          icon: "relative grid size-5 shrink-0 place-items-center",
          actionButton:
            "h-8 shrink-0 self-center rounded-sm bg-card px-3 text-sm font-semibold text-foreground shadow-control transition-shadow hover:shadow-control-hover",
          cancelButton:
            "h-8 shrink-0 self-center rounded-sm px-3 text-sm font-semibold text-muted-foreground transition-colors hover:bg-muted",
          ...toastOptions?.classNames,
        },
      }}
      {...props}
    />
  );
}
