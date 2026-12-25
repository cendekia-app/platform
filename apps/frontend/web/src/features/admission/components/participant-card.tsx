import type { SessionBrief } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";

import { type Applicant, applicantFacts } from "../model/applicant-facts";
import { sessionTime, stepName, type StepKind } from "../model/steps";
import { PrintSheet, type School } from "./print-sheet";

type Participant = Applicant & {
  school: School | undefined;
  steps: readonly { kind: StepKind; settled: boolean; session?: SessionBrief | undefined }[];
};

/** What a child brings to the selection: its number and when it is expected (0059 FR-017). */
export function PrintCard({ school, steps, ...applicant }: Participant) {
  return (
    <PrintSheet
      label={m.adm_card_print()}
      school={school}
      language={applicant.language}
      sheet={() => ({
        title: m.adm_card(),
        facts: applicantFacts(applicant),
        body: (
          <>
            <table className="mt-6 w-full border-collapse text-left">
              <thead>
                <tr className="doc-rule border-b">
                  <th className="py-1.5 pr-4">{m.adm_session_step()}</th>
                  <th className="py-1.5 pr-4">{m.adm_session_when()}</th>
                  <th className="py-1.5">{m.adm_session_place()}</th>
                </tr>
              </thead>
              <tbody>
                {steps.map(({ kind, session, settled }) => (
                  <tr key={kind} className="doc-rule border-b align-top">
                    <td className="py-1.5 pr-4">{stepName(kind)}</td>
                    <td className="py-1.5 pr-4">
                      {session
                        ? sessionTime(session)
                        : settled
                          ? m.apply_step_done()
                          : m.adm_card_no_time()}
                    </td>
                    <td className="py-1.5">{session?.place ?? "-"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
            <p className="mt-6">{m.adm_card_bring()}</p>
          </>
        ),
      })}
    />
  );
}
