import type { Application, Intake, StepProgress } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";

import { useLetterhead } from "~/hooks/use-letterhead";

import { movesOf, waveName, type Access } from "../model/intake";
import { resultOf, sessionTime, stepName } from "../model/steps";
import { PrintCard } from "./participant-card";

export type StepMove = { move: "record" | "waive" | "void"; step: StepProgress };

/** Where one child stands in each step of the selection, and what the office may do about it. */
export function ApplicationSteps({
  unit,
  wave,
  row,
  can,
  onMove,
}: {
  unit: string;
  wave: Intake;
  row: Application;
  can: Access;
  onMove: (move: StepMove) => void;
}) {
  const school = useLetterhead(unit).data;
  const open = !row.erased && row.status === "registered";
  return (
    <section>
      <div className="mb-2 flex min-h-9 flex-wrap items-center justify-between gap-2">
        <h3 className="text-sm font-medium">{m.adm_steps()}</h3>
        {open && (
          <PrintCard
            participant={
              school && {
                school,
                number: row.number,
                name: row.name,
                birthDate: row.birthDate,
                wave: waveName(wave),
                grade: wave.gradeLevelName,
                steps: row.steps,
              }
            }
          />
        )}
      </div>
      <ul className="divide-y rounded-lg border text-sm">
        {row.steps.map((step) => {
          const { kind, session, result } = step;
          const name = stepName(kind);
          const shown = result && resultOf(result);
          const waived = result?.outcome === "waived";
          return (
            <li key={kind} className="flex flex-col gap-2 px-4 py-3">
              <div className="flex items-start justify-between gap-4">
                <span className="min-w-0">
                  <span className="block font-medium">{name}</span>
                  <span className="block text-muted-foreground">
                    {session
                      ? [sessionTime(session), session.place].join(", ")
                      : m.adm_session_none()}
                  </span>
                </span>
                {shown ? (
                  <Badge tone={shown.tone}>{shown.text}</Badge>
                ) : (
                  <span className="shrink-0 text-muted-foreground">{m.adm_result_none()}</span>
                )}
              </div>
              {result?.note && (
                <p className="wrap-anywhere whitespace-pre-line text-muted-foreground">
                  {result.note}
                </p>
              )}
              {open && (can.record || can.register) && (
                <div className="flex flex-wrap gap-2">
                  {can.record && !waived && (
                    <Button
                      size="sm"
                      aria-label={`${result ? m.adm_result_edit() : m.adm_result_add()}: ${name}`}
                      onClick={() => onMove({ move: "record", step })}
                    >
                      {result ? m.adm_result_edit() : m.adm_result_add()}
                    </Button>
                  )}
                  {movesOf(row, can).edit && (
                    <Button
                      size="sm"
                      variant="ghost"
                      aria-label={`${result ? m.adm_result_void() : m.adm_waive()}: ${name}`}
                      onClick={() => onMove({ move: result ? "void" : "waive", step })}
                    >
                      {result ? m.adm_result_void() : m.adm_waive()}
                    </Button>
                  )}
                </div>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
