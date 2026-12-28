import type { ChildHoliday, ChildLeave, LeaveCompanyForm } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { useState } from "react";

import { CompanyFields } from "~/components/forms/company-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { companyOf, holidayCompanies, holidaySpan, pickupLine } from "~/lib/boarding-leave";
import { momentText } from "~/lib/day-text";

import { setStayPickup } from "../hooks/child-api";
import { pickupOf } from "../model/holidays";

/** The holidays of the child's dormitory, and for a guardian who fetches the child (0063 FR-020). */
export function ChildHolidays({
  child,
  holidays,
  leaves,
  onSaved,
}: {
  child: string;
  holidays: readonly ChildHoliday[];
  /** Left out for a student, who reads the days only. */
  leaves?: readonly ChildLeave[] | undefined;
  onSaved?: () => void;
}) {
  const [asked, ask] = useState<ChildHoliday>();
  return (
    <section aria-label={m.brd_holiday()}>
      <h3 className="font-medium">{m.brd_holiday()}</h3>
      <ul className="mt-1 divide-y divide-border">
        {holidays.map((holiday) => {
          const leave = leaves && pickupOf(holiday.id, leaves);
          return (
            <li key={holiday.id} className="flex flex-col gap-1 py-3 text-sm">
              <span className="font-medium">{holiday.name}</span>
              <span className="text-muted-foreground">{holidaySpan(holiday)}</span>
              {holiday.message && <p className="whitespace-pre-line">{holiday.message}</p>}
              {leaves && (
                <>
                  <span>{leave ? pickupLine(leave) : m.hol_pickup_empty()}</span>
                  {leave?.wentAt && (
                    <span className="text-muted-foreground">
                      {m.hol_left({ moment: momentText(leave.wentAt) })}
                    </span>
                  )}
                  {leave?.returnedAt && (
                    <span className="text-muted-foreground">
                      {m.hol_returned({ moment: momentText(leave.returnedAt) })}
                    </span>
                  )}
                  {!leave?.wentAt && (
                    <Button className="mt-2 min-h-11 self-start" onClick={() => ask(holiday)}>
                      {leave ? m.hol_pickup_change() : m.hol_pickup_set()}
                    </Button>
                  )}
                </>
              )}
            </li>
          );
        })}
      </ul>
      {asked && (
        <PickupDialog
          child={child}
          holiday={asked}
          onSaved={() => {
            onSaved?.();
            ask(undefined);
          }}
          onClose={() => ask(undefined)}
        />
      )}
    </section>
  );
}

function PickupDialog({
  child,
  holiday,
  onSaved,
  onClose,
}: {
  child: string;
  holiday: ChildHoliday;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [company, setCompany] = useState<LeaveCompanyForm["company"]>("guardian");
  return (
    <FormDialog
      title={m.hol_pickup_set()}
      description={m.hol_pickup_hint()}
      submit={m.hol_pickup_save()}
      send={(_, form) => setStayPickup(child, holiday.id, companyOf(form, company))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <CompanyFields
          label={m.hol_with()}
          words={holidayCompanies}
          company={company}
          onCompany={(next) => {
            setCompany(next);
            changed();
          }}
          errors={errors}
          changed={changed}
        />
      )}
    </FormDialog>
  );
}
