import type { AssignmentPupil } from "@cendekia/api-client/learning";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";

import type { Work } from "../hooks/use-work";
import { shown } from "../model/work";
import { ScoreInput, StateSelect } from "./work-controls";

/** Reads the work of one pupil after the other, with the score and a note beside it. The class is saved as a whole. */
export function WorkSheet({
  pupils,
  open,
  work,
  scored,
  editable,
  onOpen,
}: {
  pupils: readonly AssignmentPupil[];
  open: string;
  work: Work;
  scored: boolean;
  editable: boolean;
  onOpen: (student: string | undefined) => void;
}) {
  const index = pupils.findIndex(({ studentId }) => studentId === open);
  const pupil = pupils[index];
  const next = pupils[index + 1];
  if (!pupil) return null;
  const { name, sent } = pupil;
  const { state, note = "" } = shown(pupil, work.drafts);
  const controls = { pupil, work, editable };
  return (
    <Sheet open onOpenChange={(visible) => !visible && onOpen(undefined)}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{name}</SheetTitle>
          {sent && (
            <SheetDescription>
              {m.lrn_sent_at({ time: formatDateTime(new Date(sent.at)) })}
            </SheetDescription>
          )}
        </SheetHeader>
        <SheetBody key={pupil.studentId} className="flex flex-col gap-5">
          {sent && <p className="text-sm wrap-anywhere whitespace-pre-line">{sent.text}</p>}
          <Field label={m.lrn_state()}>
            <StateSelect {...controls} />
          </Field>
          {scored && (
            <Field label={m.lrn_score()}>
              <ScoreInput {...controls} />
            </Field>
          )}
          <Field label={m.lrn_note()} hint={state ? undefined : m.lrn_note_needs_state()}>
            <Textarea
              maxLength={500}
              disabled={!editable || !state}
              value={note}
              onChange={(event) => work.note(pupil, event.target.value)}
            />
          </Field>
        </SheetBody>
        <SheetFooter>
          <Button onClick={() => onOpen(undefined)}>{m.exm_done()}</Button>
          {next && (
            <Button variant="primary" onClick={() => onOpen(next.studentId)}>
              {m.exm_next_pupil()}
            </Button>
          )}
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
