import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import type { ReactNode } from "react";

import { Facts, type Fact } from "~/components/display/fact-list";

/** One record read in full, with what the reader may do about it. */
export function DetailSheet({
  title,
  items,
  actions,
  onClose,
}: {
  title: string;
  items: Fact[];
  /** The main action last. */
  actions?: ReactNode;
  onClose: () => void;
}) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <Facts items={items} />
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" className="sm:mr-auto" onClick={onClose}>
            {m.hr_close()}
          </Button>
          {actions}
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
