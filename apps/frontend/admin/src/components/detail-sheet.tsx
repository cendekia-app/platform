import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import type { ReactNode } from "react";

/** One record read in full beside its list, with what can be done to it at the foot. */
export function DetailSheet({
  title,
  status,
  actions,
  onClose,
  children,
}: {
  title: string;
  status?: ReactNode;
  actions?: ReactNode;
  onClose: () => void;
  children: ReactNode;
}) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <span className="flex flex-wrap items-center gap-2">
            <SheetTitle>{title}</SheetTitle>
            {status}
          </span>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-6">{children}</SheetBody>
        {actions && <SheetFooter>{actions}</SheetFooter>}
      </SheetContent>
    </Sheet>
  );
}

/** A titled part of a record's sheet. */
export function Section({
  title,
  action,
  children,
}: {
  title: string;
  action?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="flex flex-col gap-3">
      <div className="flex min-h-8 flex-wrap items-center justify-between gap-x-3 gap-y-2">
        <h3 className="text-sm font-semibold">{title}</h3>
        {action}
      </div>
      {children}
    </section>
  );
}
