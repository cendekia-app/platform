import { ApiError } from "@cendekia/api-client";
import type { ApplicationRow, Intake } from "@cendekia/api-client/admission";
import { formatDate, formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { shift } from "@cendekia/ui/lib/calendar";
import { ArrowDownIcon, ArrowUpIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { admissionApi } from "../hooks/admission-api";
import { text } from "../model/form";
import { forecast, shifted } from "../model/intake";

/** The operator asks the principal to decide. Equal ranks at the last seat are placed by hand, with a reason. */
export function ProposeSheet({
  unit,
  wave,
  onSaved,
  onClose,
}: {
  unit: string;
  wave: Intake;
  onSaved: (wave: Intake) => void;
  onClose: () => void;
}) {
  const [tied, setTied] = useState<ApplicationRow[]>([]);
  const next = forecast(wave);
  return (
    <FormDialog
      title={m.adm_propose()}
      description={m.adm_propose_about()}
      submit={m.adm_propose_submit()}
      send={async (_, form) => {
        const plan = {
          offerUntil: text(form, "offerUntil"),
          ...(tied.length
            ? { tieOrder: tied.map(({ id }) => id), tieReason: text(form, "tieReason") }
            : {}),
        };
        try {
          return await admissionApi.propose(unit, wave, plan);
        } catch (error) {
          if (!(error instanceof ApiError) || !error.type?.endsWith("/selection-tie")) throw error;
          const numbers = new Set(error.errors.map(({ message }) => Number(message)));
          const ready = await admissionApi.everyone(unit, wave.id, "registered");
          setTied(ready.filter(({ number }) => numbers.has(number)));
          throw new FormError(m.adm_tie_found());
        }
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Facts
            items={[
              { label: m.adm_state_ready(), value: formatNumber(wave.counts.ready) },
              { label: m.adm_free_seats(), value: formatNumber(wave.freeSeats) },
              ...(wave.counts.reserve
                ? [{ label: m.adm_reserve_first(), value: formatNumber(wave.counts.reserve) }]
                : []),
              { label: m.adm_will_offer(), value: formatNumber(next.offered), strong: true },
              ...(next.reserve
                ? [{ label: m.adm_will_reserve(), value: formatNumber(next.reserve) }]
                : []),
            ]}
          />
          <UntilField unit={unit} error={errors.offerUntil} changed={changed} />
          {tied.length > 0 && (
            <>
              <TieList
                rows={tied}
                scored={wave.order === "score"}
                onOrder={(rows) => {
                  changed();
                  setTied(rows);
                }}
              />
              <Field label={m.adm_tie_reason()} hint={m.adm_tie_hint()} error={errors.tieReason}>
                <Input
                  name="tieReason"
                  required
                  maxLength={200}
                  pattern=".*\S.*"
                  title={m.form_required()}
                />
              </Field>
            </>
          )}
        </>
      )}
    </FormDialog>
  );
}

/** The last day to re-register, a week from today unless somebody chooses another. */
export function UntilField({
  unit,
  error,
  changed,
}: {
  unit: string;
  error: string | undefined;
  changed: () => void;
}) {
  const [now] = useState(() => new Date());
  const today = formatIsoDate(now, { timeZone: asTimeZone(useQuery(unitZoneQuery(unit)).data) });
  return (
    <Field label={m.adm_offer_until()} hint={m.adm_offer_until_hint()} error={error}>
      <DatePicker
        name="offerUntil"
        required
        min={today}
        defaultValue={shift(today, { days: 7 })}
        onChange={changed}
      />
    </Field>
  );
}

function TieList({
  rows,
  scored,
  onOrder,
}: {
  rows: ApplicationRow[];
  scored: boolean;
  onOrder: (rows: ApplicationRow[]) => void;
}) {
  return (
    <section>
      <h3 className="mb-2 text-sm font-medium">{m.adm_tie_order()}</h3>
      <ol className="divide-y rounded-lg border text-sm">
        {rows.map((row, index) => (
          <li key={row.id} className="flex min-h-12 items-center gap-3 py-1.5 pr-1.5 pl-4">
            <span className="w-5 shrink-0 text-muted-foreground tabular">{index + 1}</span>
            <span className="min-w-0 flex-1">
              <span className="block truncate font-medium">{row.name}</span>
              <span className="block text-muted-foreground tabular">
                {[
                  m.adm_number({ number: row.number }),
                  scored && row.score !== undefined
                    ? m.adm_score_is({ score: formatNumber(row.score) })
                    : row.birthDate && formatDate(row.birthDate),
                ]
                  .filter(Boolean)
                  .join(", ")}
              </span>
            </span>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label={m.adm_tie_up({ name: row.name })}
              disabled={index === 0}
              onClick={() => onOrder(shifted(rows, index, -1))}
            >
              <ArrowUpIcon aria-hidden />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label={m.adm_tie_down({ name: row.name })}
              disabled={index === rows.length - 1}
              onClick={() => onOrder(shifted(rows, index, 1))}
            >
              <ArrowDownIcon aria-hidden />
            </Button>
          </li>
        ))}
      </ol>
    </section>
  );
}
