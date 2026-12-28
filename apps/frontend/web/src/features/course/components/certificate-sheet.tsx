import type { CourseCertificate } from "@cendekia/api-client/course";

import { PaperSheet } from "~/components/documents/paper-sheet";
import { certificateKinds } from "~/lib/course";

import { CertificatePaper } from "./certificate-paper";

/** The certificate as it prints (0065 UX-003). */
export const CertificateSheet = ({
  certificate,
  onClose,
}: {
  certificate: CourseCertificate;
  onClose: () => void;
}) => (
  <PaperSheet
    title={certificateKinds[certificate.kind]()}
    description={certificate.learner}
    landscape
    paper={<CertificatePaper certificate={certificate} />}
    onClose={onClose}
  />
);
