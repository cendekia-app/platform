import type { StudentTahfizh } from "@cendekia/api-client/tahfizh";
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
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PaperPreview, PrintJob } from "~/components/documents/paper";
import { useHijri } from "~/hooks/use-hijri";
import { useLetterhead } from "~/hooks/use-letterhead";

import { TahfizhPaper } from "./tahfizh-paper";

/** The report as it prints, before it goes to the printer. */
export function PaperSheet({
  unit,
  pupil,
  onClose,
}: {
  unit: string;
  pupil: StudentTahfizh;
  onClose: () => void;
}) {
  const school = useLetterhead(unit);
  const hijriOf = useHijri(unit);
  const [printing, print] = useState(false);
  const paper = school.data && (
    <TahfizhPaper school={school.data} pupil={pupil} hijriOf={hijriOf} />
  );
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{m.thf_paper_title()}</SheetTitle>
          <SheetDescription>{pupil.studentName}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <ListState query={school} explain={errorMessage}>
            {() => (
              <div className="rounded-lg bg-muted p-3">
                <PaperPreview>{paper}</PaperPreview>
              </div>
            )}
          </ListState>
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" onClick={onClose}>
            {m.thf_back()}
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto"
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
