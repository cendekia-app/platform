import type { CourseCertificate } from "@cendekia/api-client/course";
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

import { PaperPreview, PrintJob } from "~/components/documents/paper";
import { certificateKinds } from "~/lib/course";

import { CertificatePaper } from "./certificate-paper";

/** The certificate as it prints (0065 UX-003). */
export function CertificateSheet({
  certificate,
  onClose,
}: {
  certificate: CourseCertificate;
  onClose: () => void;
}) {
  const [printing, print] = useState(false);
  const paper = <CertificatePaper certificate={certificate} />;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{certificateKinds[certificate.kind]()}</SheetTitle>
          <SheetDescription>{certificate.learner}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <div className="rounded-lg bg-muted p-3">
            <PaperPreview landscape>{paper}</PaperPreview>
          </div>
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" className="pointer-coarse:min-h-11" onClick={onClose}>
            {m.thf_back()}
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto pointer-coarse:min-h-11"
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
