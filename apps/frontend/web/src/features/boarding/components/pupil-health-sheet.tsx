import type { KeptVisit, StudentHealth } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { momentText } from "~/lib/boarding-leave";
import { formText } from "~/lib/form-text";
import { outcomeLine } from "~/lib/health-visit";

import { boardingApi, keys } from "../hooks/boarding-api";
import { AllergyNotice } from "./allergy-notice";

/** All the health post knows about one pupil (0063 FR-015). */
export function PupilHealthSheet({
  unit,
  student,
  onVisit,
  onSaved,
  onClose,
}: {
  unit: string;
  student: string;
  /** Absent for a pupil who has no bed any more. */
  onVisit?: () => void;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [asked, ask] = useState<"note" | KeptVisit>();
  const query = useQuery({
    queryKey: keys.health(unit, student),
    queryFn: () => boardingApi.health(unit, student),
    gcTime: 0,
  });
  const back = () => ask(undefined);
  const settle = (text: string) => {
    back();
    onSaved(text);
  };
  if (asked === "note" && query.data)
    return <NoteSheet unit={unit} pupil={query.data} onSaved={settle} onClose={back} />;
  if (typeof asked === "object")
    return (
      <ReasonDialog
        title={m.hps_void()}
        about={m.hps_void_about()}
        action={m.hps_void()}
        example={m.hps_void_example()}
        send={(reason) => boardingApi.voidVisit(unit, asked.id, reason)}
        onDone={() => settle(m.hps_voided())}
        onClose={back}
      />
    );
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{query.data?.studentName ?? "…"}</SheetTitle>
          <SheetDescription>{m.hpo_title()}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {({ note, visits }) => (
              <div className="flex flex-col gap-6">
                <AllergyNotice note={note} />
                {onVisit && (
                  <div className="flex flex-wrap gap-2">
                    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={onVisit}>
                      {m.hps_new()}
                    </Button>
                    <Button className="pointer-coarse:min-h-11" onClick={() => ask("note")}>
                      {m.hps_note_change()}
                    </Button>
                  </div>
                )}
                <Visits items={visits} onVoid={ask} />
              </div>
            )}
          </ListState>
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function Visits({
  items,
  onVoid,
}: {
  items: readonly KeptVisit[];
  onVoid: (visit: KeptVisit) => void;
}) {
  return (
    <section className="flex flex-col gap-1">
      <h3 className="font-medium">{m.hps_visits()}</h3>
      {items.length === 0 && <p className="text-sm text-muted-foreground">{m.hps_no_visits()}</p>}
      <ul className="divide-y">
        {items.map((visit) => (
          <li key={visit.id} className="flex flex-col gap-1 py-3 text-sm">
            <span className="text-muted-foreground tabular">{momentText(visit.visitedAt)}</span>
            <span className="font-medium wrap-anywhere">{visit.complaint}</span>
            <span className="wrap-anywhere">{visit.care}</span>
            {visit.medicine && (
              <span className="wrap-anywhere">
                {m.hpo_medicine()}: {visit.medicine}
              </span>
            )}
            <span>{outcomeLine(visit)}</span>
            {visit.staffName && (
              <span className="text-muted-foreground">{m.hps_by({ name: visit.staffName })}</span>
            )}
            {visit.voidReason ? (
              <p className="text-destructive-ink">
                {m.hps_voided_line({ reason: visit.voidReason })}
              </p>
            ) : (
              visit.mine && (
                <Button
                  variant="ghost"
                  className="-ml-3 self-start pointer-coarse:min-h-11"
                  aria-label={`${m.hps_void()} ${momentText(visit.visitedAt)}`}
                  onClick={() => onVoid(visit)}
                >
                  {m.hps_void()}
                </Button>
              )
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}

function NoteSheet({
  unit,
  pupil,
  onSaved,
  onClose,
}: {
  unit: string;
  pupil: StudentHealth;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.hps_note_change()}
      description={pupil.studentName}
      submit={m.hps_note_change()}
      send={(_, form) =>
        boardingApi.setNote(unit, pupil.studentId, formText(form, "note"), pupil.noteVersion)
      }
      onSaved={() => onSaved(m.hps_note_saved())}
      onClose={onClose}
    >
      {(errors) => (
        <Field label={m.hps_note()} hint={m.hps_note_hint()} error={errors.note}>
          <Textarea name="note" rows={5} maxLength={1000} defaultValue={pupil.note} />
        </Field>
      )}
    </FormDialog>
  );
}
