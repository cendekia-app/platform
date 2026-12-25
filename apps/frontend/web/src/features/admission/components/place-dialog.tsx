import type { IntakeSessions, SelectionSession } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

import { stepsApi } from "../hooks/steps-api";
import { candidates, sessionTime, stepName } from "../model/steps";

/** Says who sits in a session. Whoever has no day for this step yet comes first. */
export function PlaceDialog({
  unit,
  all,
  session,
  onSaved,
  onClose,
}: {
  unit: string;
  all: IntakeSessions;
  session: SelectionSession;
  onSaved: (session: SelectionSession) => void;
  onClose: () => void;
}) {
  const rows = candidates(all, session);
  const [chosen, choose] = useState<ReadonlySet<string>>(
    () => new Set(session.children.map(({ applicationId }) => applicationId)),
  );
  const { room } = session;
  const waiting = rows.filter((row) => !row.elsewhere && !chosen.has(row.applicationId));
  const free = Math.max(0, room - chosen.size);
  return (
    <FormDialog
      wide
      title={m.adm_session_place_children()}
      description={m.adm_session_place_about({
        step: stepName(session.step),
        time: sessionTime(session),
        room: formatNumber(room),
      })}
      submit={m.adm_save()}
      send={async () => {
        if (chosen.size > room)
          throw new FormError(m.adm_session_too_many({ room: formatNumber(room) }));
        return stepsApi.place(unit, session, [...chosen]);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => {
        const pick = (ids: string[], on: boolean) => {
          changed();
          const next = new Set(chosen);
          for (const id of ids)
            if (on) next.add(id);
            else next.delete(id);
          choose(next);
        };
        if (!rows.length)
          return <p className="text-sm text-muted-foreground">{m.adm_session_nobody_left()}</p>;
        return (
          <>
            <div className="flex min-h-9 flex-wrap items-center justify-between gap-2 text-sm">
              <output className="font-medium tabular">
                {m.adm_session_chosen({
                  count: formatNumber(chosen.size),
                  room: formatNumber(room),
                })}
              </output>
              {waiting.length > 0 && free > 0 && (
                <Button
                  onClick={() =>
                    pick(
                      waiting.slice(0, free).map(({ applicationId }) => applicationId),
                      true,
                    )
                  }
                >
                  {m.adm_session_fill()}
                </Button>
              )}
            </div>
            <ul className="divide-y rounded-lg border text-sm">
              {rows.map(({ applicationId, name, number, fixed, elsewhere }) => (
                <li key={applicationId}>
                  <label className="flex min-h-12 cursor-pointer items-center gap-3 px-4 py-2 has-disabled:cursor-not-allowed">
                    <Checkbox
                      checked={chosen.has(applicationId)}
                      disabled={fixed}
                      onCheckedChange={(on) => pick([applicationId], on === true)}
                    />
                    <span className="min-w-0 flex-1">
                      <span className="block font-medium wrap-anywhere">{name}</span>
                      {(elsewhere || fixed) && (
                        <span className="block text-muted-foreground">
                          {elsewhere
                            ? m.adm_session_elsewhere({ time: sessionTime(elsewhere) })
                            : m.apply_step_done()}
                        </span>
                      )}
                    </span>
                    <span className="shrink-0 text-muted-foreground tabular">
                      {m.adm_number({ number })}
                    </span>
                  </label>
                </li>
              ))}
            </ul>
          </>
        );
      }}
    </FormDialog>
  );
}
