import type { StudentTahfizh } from "@cendekia/api-client/tahfizh";
import { m } from "@cendekia/i18n/messages";

import { PaperSheet } from "~/components/documents/paper-sheet";
import { useHijri } from "~/hooks/use-hijri";
import { useLetterhead } from "~/hooks/use-letterhead";

import { TahfizhPaper } from "./tahfizh-paper";

/** The report of a pupil's memorisation as it prints (0061 FR-010). */
export function ReportSheet({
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
  return (
    <PaperSheet
      title={m.thf_paper_title()}
      description={pupil.studentName}
      query={school}
      paper={school.data && <TahfizhPaper school={school.data} pupil={pupil} hijriOf={hijriOf} />}
      onClose={onClose}
    />
  );
}
