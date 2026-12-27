import type {
  Deposit,
  DepositForm,
  PupilTahfizh,
  TahfizhProgress,
  Verse,
} from "@cendekia/api-client/tahfizh";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { BookOpenTextIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { TapChoice } from "~/components/forms/tap-choice";
import { formText } from "~/lib/form-text";
import { fluencyName } from "~/lib/memorisation";
import { passageText } from "~/lib/mushaf";
import { addDays } from "~/lib/week";

import { tahfizhApi } from "../hooks/tahfizh-api";
import { daysBack, isBackwards, startAt } from "../model/passage";
import { PassageFields } from "./passage-fields";

type Kind = Deposit["kind"];
type Fluency = Deposit["fluency"];

const kinds: { value: Kind; label: string }[] = [
  { value: "new", label: m.hafalan_kind_new() },
  { value: "revision", label: m.hafalan_kind_revision() },
  { value: "earlier", label: m.thf_kind_earlier_short() },
];
const fluencies = (["fluent", "hesitant", "repeat"] as const).map((value) => ({
  value,
  label: fluencyName[value](),
}));

/** Writes down what a pupil recites, starting where the last new deposit ended (0061 UX-001). */
export function DepositSheet({
  unit,
  pupil,
  juz,
  today,
  onSaved,
  onOpenPupil,
  onClose,
}: {
  unit: string;
  pupil: PupilTahfizh;
  onSaved: () => void;
  onOpenPupil: () => void;
  onClose: () => void;
} & Pick<TahfizhProgress, "juz" | "today">) {
  const [kind, setKind] = useState<Kind>("new");
  const [fluency, setFluency] = useState<Fluency>("fluent");
  const [passage, setPassage] = useState(() => startAt(pupil.next));
  const earlier = kind === "earlier";

  const send = (key: string, form: FormData) => {
    const first = passage.first as Verse;
    const last = passage.last as Verse;
    if (isBackwards(first, last)) throw new FormError(m.thf_backwards());
    const deposit: DepositForm = {
      studentId: pupil.studentId,
      kind,
      fluency: earlier ? "fluent" : fluency,
      first,
      last,
      heardOn: earlier ? today : formText(form, "heardOn"),
      note: formText(form, "note"),
    };
    return tahfizhApi.record(unit, key, deposit);
  };

  return (
    <FormDialog
      title={pupil.studentName}
      description={
        pupil.last
          ? m.thf_record_last({
              passage: passageText(pupil.last.first, pupil.last.last),
              fluency: fluencyName[pupil.last.fluency]().toLocaleLowerCase("id"),
            })
          : m.thf_record_first()
      }
      submit={m.thf_record()}
      send={send}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Button className="self-start pointer-coarse:min-h-11" onClick={onOpenPupil}>
            <BookOpenTextIcon aria-hidden />
            {m.thf_open()}
          </Button>
          <div className="flex flex-col gap-1.5">
            <TapChoice
              label={m.thf_kind()}
              options={kinds}
              value={kind}
              onChange={(next) => {
                if (next) setKind(next);
                changed();
              }}
            />
            {earlier && <Hint>{m.thf_kind_earlier_hint()}</Hint>}
          </div>
          <PassageFields
            value={passage}
            juz={kind === "new" ? undefined : juz}
            errors={errors}
            onChange={(next) => {
              setPassage(next);
              changed();
            }}
          />
          {!earlier && (
            <>
              <div className="flex flex-col gap-1.5">
                <TapChoice
                  label={m.thf_fluency()}
                  options={fluencies}
                  value={fluency}
                  onChange={(next) => {
                    if (next) setFluency(next);
                    changed();
                  }}
                />
                {kind === "new" && fluency === "repeat" && <Hint>{m.thf_repeat_hint()}</Hint>}
              </div>
              <Field label={m.thf_day()} error={errors.heardOn}>
                <DatePicker
                  name="heardOn"
                  required
                  defaultValue={today}
                  today={today}
                  min={addDays(today, -daysBack)}
                  max={today}
                  onChange={changed}
                />
              </Field>
            </>
          )}
          <Field label={m.thf_note()} hint={m.thf_note_hint()}>
            <Textarea name="note" maxLength={300} placeholder={m.thf_note_example()} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

const Hint = ({ children }: { children: string }) => (
  <p className="text-sm text-muted-foreground">{children}</p>
);
