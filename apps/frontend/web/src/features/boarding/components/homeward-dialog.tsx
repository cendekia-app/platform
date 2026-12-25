import type { LeaveCompanyForm, ResidentLeave } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { Facts } from "~/components/display/fact-list";
import { Check } from "~/components/forms/check";
import { CompanyFields } from "~/components/forms/company-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import type { WordVia } from "~/components/forms/guardian-word-fields";
import { companyOf, holidayCompanies, pickupLine } from "~/lib/boarding-leave";
import { formText } from "~/lib/form-text";

import { boardingApi } from "../hooks/boarding-api";
import { useAgreed } from "../hooks/use-agreed";
import type { Homegoer } from "../model/holidays";
import { Agreement } from "./agreement";

/**
 * Records that a pupil goes home on a holiday: with whom their guardian said in the portal, or with somebody else on a
 * guardian's word (0063 FR-021).
 */
export function HomewardDialog({
  unit,
  holiday,
  pupil,
  onSaved,
  onClose,
}: {
  unit: string;
  holiday: string;
  pupil: Homegoer;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [told, setTold] = useState<ResidentLeave | undefined>(pupil.leave);
  const [company, setCompany] = useState<LeaveCompanyForm["company"]>("guardian");
  const [via, setVia] = useState<WordVia>("phone");
  const [checked, check] = useState(false);
  const agreed = useAgreed(unit, told);
  const goes = told?.company ?? company;
  return (
    <FormDialog
      title={m.hol_go_title({ name: pupil.name })}
      description={pupil.bed}
      submit={m.hol_go()}
      send={async (key, form) => {
        if (goes === "named" && !checked) throw new FormError(m.hol_identity_first());
        return told
          ? boardingApi.go(unit, told.id, checked)
          : boardingApi.goHome(unit, key, holiday, {
              ...companyOf(form, company),
              studentId: pupil.id,
              guardianId: formText(form, "guardianId"),
              // A guardian who fetches the child stands at the gate.
              via: company === "guardian" ? "in_person" : via,
              identityChecked: checked,
            });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {told ? (
            <div className="flex flex-col items-start gap-3">
              <Facts
                items={[
                  { label: m.hol_named_by_guardian(), value: pickupLine(told) },
                  { label: m.lvo_agreed(), value: agreed ?? "–" },
                ]}
              />
              <Button
                className="pointer-coarse:min-h-11"
                onClick={() => {
                  setTold(undefined);
                  check(false);
                  changed();
                }}
              >
                {m.hol_somebody_else()}
              </Button>
            </div>
          ) : (
            <>
              <CompanyFields
                label={m.hol_with()}
                words={holidayCompanies}
                company={company}
                onCompany={(next) => {
                  setCompany(next);
                  check(false);
                  changed();
                }}
                errors={errors}
                changed={changed}
              />
              <Agreement
                label={company === "guardian" ? m.hol_fetching() : m.lvo_agreed()}
                unit={unit}
                student={pupil.id}
                via={via}
                onVia={company === "guardian" ? undefined : setVia}
                error={errors.guardianId}
                changed={changed}
              />
            </>
          )}
          {goes === "named" && (
            <Check
              label={told ? m.lvo_identity({ name: told.companionName }) : m.hol_identity_checked()}
              checked={checked}
              onChange={(next) => {
                check(next);
                changed();
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
