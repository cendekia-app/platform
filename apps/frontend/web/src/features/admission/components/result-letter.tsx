import type { IntakeDocumentsItem } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";

import { plainDay } from "~/lib/day-text";

import { type Applicant, applicantFacts } from "../model/applicant-facts";
import { paperNames } from "../model/form-plan";
import { letterText } from "../model/letter";
import { PrintSheet, type School } from "./print-sheet";

type Props = Omit<Parameters<typeof letterText>[0], "name"> &
  Applicant & {
    school: School | undefined;
    decidedOn: string | undefined;
    /** What the family brings once the child has the seat. */
    papers: readonly IntakeDocumentsItem[];
    ownPapers: readonly string[] | undefined;
    /** The office signs its letter; the one a family prints says that nobody did. */
    signed?: boolean;
  };

/** The decision about one child, for that family only: no list of names exists (0059 FR-020). */
export function PrintLetter({ school, decidedOn, papers, ownPapers, signed, ...child }: Props) {
  if (!decidedOn || !letterText(child)) return null;
  const brings = papers.length > 0 && ["offered", "accepted"].includes(child.status);
  return (
    <PrintSheet
      label={m.adm_letter_print()}
      school={school}
      language={child.language}
      sheet={() => ({
        title: m.adm_letter(),
        facts: applicantFacts(child),
        body: (
          <>
            <p className="mt-6">{letterText(child)}</p>
            {brings && (
              <p className="mt-3">
                {m.adm_letter_bring({ papers: paperNames(papers, ownPapers) })}
              </p>
            )}
            <div className="mt-8 ml-auto w-1/2 break-inside-avoid">
              <p>{m.adm_letter_decided({ date: plainDay(decidedOn) })}</p>
              <p>{m.adm_letter_from({ school: school?.name ?? "" })}</p>
              {signed && <div className="doc-sign-space" />}
            </div>
            {!signed && <p className="doc-text-small mt-8">{m.adm_letter_unsigned()}</p>}
          </>
        ),
      })}
    />
  );
}
