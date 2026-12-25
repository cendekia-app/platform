import type { Intake, OfferResult } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";

import { admissionApi } from "../hooks/admission-api";
import { text } from "../model/form";
import { UntilField } from "./propose-sheet";

/** Gives one free seat to the next reserve. The order was approved, so nobody chooses the family here. */
export function OfferSheet({
  unit,
  wave,
  onSaved,
  onClose,
}: {
  unit: string;
  wave: Intake;
  onSaved: (result: OfferResult) => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.adm_offer_title()}
      description={m.adm_offer_about()}
      submit={m.adm_offer()}
      send={(_, form) => admissionApi.offer(unit, wave, text(form, "offerUntil"))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Facts
            items={[
              { label: m.adm_free_seats(), value: formatNumber(wave.freeSeats) },
              { label: m.adm_reserve_waiting(), value: formatNumber(wave.counts.reserve) },
            ]}
          />
          <UntilField unit={unit} error={errors.offerUntil} changed={changed} />
        </>
      )}
    </FormDialog>
  );
}
