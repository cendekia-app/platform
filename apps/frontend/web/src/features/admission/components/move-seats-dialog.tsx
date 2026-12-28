import type { Intake } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

import { admissionApi } from "../hooks/admission-api";
import { text } from "../model/form";
import { seatsToMove, waveName } from "../model/intake";

/** The principal gives free seats of one track to another (0059 FR-022). */
export function MoveSeatsDialog({
  unit,
  wave,
  tracks,
  onSaved,
  onClose,
}: {
  unit: string;
  wave: Intake;
  /** The other tracks of the wave. */
  tracks: readonly Intake[];
  onSaved: (wave: Intake) => void;
  onClose: () => void;
}) {
  const [to, setTo] = useState(tracks.length === 1 ? tracks[0]?.id : undefined);
  const most = seatsToMove(wave);
  const target = tracks.find(({ id }) => id === to);
  return (
    <FormDialog
      title={m.adm_seats_move()}
      description={m.adm_seats_move_about({ wave: waveName(wave) })}
      submit={m.adm_seats_move()}
      send={async (_, form) => {
        const seats = Number(text(form, "seats"));
        if (!to) throw new FormError(m.adm_seats_move_pick());
        if (seats > most) throw new FormError(m.adm_seats_move_most({ count: most }));
        return admissionApi.moveSeats(unit, wave, {
          toIntakeId: to,
          seats,
          reason: text(form, "reason"),
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.adm_seats_move_to()} error={errors.toIntakeId}>
            <ChoiceGroup
              value={to ?? ""}
              onValueChange={(id) => {
                changed();
                setTo(id);
              }}
            >
              {tracks.map((track) => (
                <ChoiceItem key={track.id} value={track.id}>
                  <span className="block font-medium">{track.track ?? track.name}</span>
                  <span className="block text-muted-foreground tabular">
                    {m.adm_seats_move_free({
                      free: formatNumber(track.freeSeats),
                      seats: formatNumber(track.seats),
                    })}
                  </span>
                </ChoiceItem>
              ))}
            </ChoiceGroup>
          </Field>
          <Field
            label={m.adm_seats_move_count()}
            hint={m.adm_seats_move_most({ count: most })}
            error={errors.seats}
          >
            <Input
              name="seats"
              required
              inputMode="numeric"
              maxLength={4}
              pattern="[1-9][0-9]{0,3}"
              title={m.adm_seats_move_most({ count: most })}
            />
          </Field>
          <Field label={m.payout_reason()} hint={m.adm_reason_hint()} error={errors.reason}>
            <Input
              name="reason"
              required
              maxLength={200}
              pattern=".*\S.*"
              title={m.form_required()}
              placeholder={m.adm_seats_move_example()}
            />
          </Field>
          {(wave.waitingSelection || target?.waitingSelection) && (
            <Notice tone="warning" title={m.adm_seats_move_stale()} />
          )}
        </>
      )}
    </FormDialog>
  );
}
