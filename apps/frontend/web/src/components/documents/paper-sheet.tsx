import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { PrinterIcon } from "@phosphor-icons/react";
import { type ComponentProps, type ReactNode, useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { PaperPreview, PrintJob } from "./paper";

/** One document as it prints, before it goes to the printer. `query` is what the paper still waits for. */
export function PaperSheet({
  title,
  description,
  landscape,
  query,
  paper,
  onClose,
}: {
  title: string;
  description: string;
  landscape?: boolean;
  query?: ComponentProps<typeof ListState>["query"];
  /** Nothing until the query has answered. */
  paper: ReactNode;
  onClose: () => void;
}) {
  const [printing, print] = useState(false);
  const preview = (
    <div className="rounded-lg bg-muted p-3">
      <PaperPreview landscape={landscape}>{paper}</PaperPreview>
    </div>
  );
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
          <SheetDescription>{description}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          {query ? (
            <ListState query={query} explain={errorMessage}>
              {() => preview}
            </ListState>
          ) : (
            preview
          )}
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" className="pointer-coarse:min-h-11" onClick={onClose}>
            {m.thf_back()}
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto pointer-coarse:min-h-11"
            disabled={!paper}
            onClick={() => print(true)}
          >
            <PrinterIcon aria-hidden />
            {m.exm_print()}
          </Button>
        </SheetFooter>
        {printing && <PrintJob onDone={() => print(false)}>{paper}</PrintJob>}
      </SheetContent>
    </Sheet>
  );
}
