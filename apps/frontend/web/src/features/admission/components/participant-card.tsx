import type { SessionBrief } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { PrinterIcon } from "@phosphor-icons/react";
import { type ComponentProps, useState } from "react";

import { Letterhead, Paper, PrintJob } from "~/components/documents/paper";
import { plainDay } from "~/lib/day-text";

import { sessionTime, stepName, type StepKind } from "../model/steps";

type Participant = {
  school: ComponentProps<typeof Letterhead>;
  number: number;
  name: string;
  birthDate?: string | undefined;
  wave: string;
  grade: string;
  steps: readonly { kind: StepKind; settled: boolean; session?: SessionBrief | undefined }[];
};

/** What a child brings to the selection: its number and when it is expected (0059 FR-017). */
export function PrintCard({ participant }: { participant: Participant | undefined }) {
  const [printing, print] = useState(false);
  if (!participant) return null;
  const { school, number, name, birthDate, wave, grade, steps } = participant;
  const facts = [
    { label: m.adm_number_label(), value: String(number) },
    { label: m.adm_child(), value: name },
    ...(birthDate ? [{ label: m.pupil_birthday(), value: plainDay(birthDate) }] : []),
    { label: m.adm_wave(), value: wave },
    { label: m.adm_grade(), value: grade },
  ];
  return (
    <>
      <Button onClick={() => print(true)}>
        <PrinterIcon aria-hidden />
        {m.adm_card_print()}
      </Button>
      {printing && (
        <PrintJob onDone={() => print(false)}>
          <Paper>
            <Letterhead {...school} />
            <h1 className="mt-6 text-center font-bold uppercase">{m.adm_card()}</h1>
            <dl className="mt-5 grid grid-cols-[45mm_1fr] gap-y-1.5">
              {facts.map(({ label, value }) => (
                <div key={label} className="contents">
                  <dt>{label}</dt>
                  <dd className="font-bold">{value}</dd>
                </div>
              ))}
            </dl>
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
          </Paper>
        </PrintJob>
      )}
    </>
  );
}
