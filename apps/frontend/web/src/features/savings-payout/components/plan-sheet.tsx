import type { PayoutBatch } from "@cendekia/api-client/finance";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { CheckList } from "~/components/forms/check-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { payoutApi } from "../hooks/payout-api";
import { busyClasses } from "../model/payout";

/** The treasurer names the day and the classes; the principal decides on it as one. */
export function PlanSheet({
  unit,
  batches,
  onSaved,
  onClose,
}: {
  unit: string;
  batches: PayoutBatch[];
  onSaved: (batch: PayoutBatch) => void;
  onClose: () => void;
}) {
  const [picked, pick] = useState<string[]>([]);
  const [missing, setMissing] = useState(false);
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const classes = useQuery({
    queryKey: ["cash", unit, "payouts", "classes"],
    queryFn: () => payoutApi.classes(unit),
  });
  const busy = busyClasses(batches);
  const free = classes.data?.filter(({ id }) => !busy.has(id)) ?? [];
  return (
    <FormDialog
      wide
      title={m.payout_plan()}
      description={m.payout_plan_about()}
      submit={m.payout_plan_submit()}
      send={async (key, form) => {
        setMissing(picked.length === 0);
        if (picked.length === 0) throw new FormError(m.payout_plan_no_class());
        const day = form.get("payOn");
        return payoutApi.plan(unit, key, typeof day === "string" ? day : "", picked);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        const choose = (next: string[]) => {
          changed();
          setMissing(false);
          pick(next);
        };
        return (
          <>
            <Field label={m.payout_day()} error={errors.payOn}>
              <DatePicker
                name="payOn"
                required
                min={formatIsoDate(new Date(), { timeZone })}
                onChange={changed}
              />
            </Field>
            <ListState
              query={classes}
              explain={errorMessage}
              empty={
                classes.data && free.length === 0 ? (
                  <p className="text-sm text-muted-foreground">
                    {classes.data.length ? m.payout_plan_no_free() : m.payout_plan_no_classes()}
                  </p>
                ) : undefined
              }
            >
              {(all) => (
                <div className="flex flex-col gap-2">
                  <CheckList
                    label={m.payout_classes()}
                    options={free.map(({ id, name }) => ({ value: id, label: name }))}
                    value={picked}
                    onChange={choose}
                    {...(missing ? { error: m.payout_plan_no_class() } : {})}
                  />
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <Button
                      type="button"
                      variant="ghost"
                      onClick={() =>
                        choose(picked.length === free.length ? [] : free.map(({ id }) => id))
                      }
                    >
                      {picked.length === free.length ? m.payout_plan_none() : m.payout_plan_all()}
                    </Button>
                    {free.length < all.length && (
                      <p className="text-sm text-muted-foreground">
                        {m.payout_plan_busy({ count: all.length - free.length })}
                      </p>
                    )}
                  </div>
                </div>
              )}
            </ListState>
          </>
        );
      }}
    </FormDialog>
  );
}
