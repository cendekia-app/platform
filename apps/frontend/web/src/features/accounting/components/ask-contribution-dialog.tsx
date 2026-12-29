import type { Contribution, UnitOfFoundation } from "@cendekia/api-client/accounting";
import { formatCalendarMonth } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { transfersApi } from "../hooks/transfers-api";
import { monthOf, monthsBetween, moveMonth } from "../model/months";
import { shareOf } from "../model/transfers";

type How = "fixed" | "share";

/** The office asks one school for a monthly amount, fixed or as a share of the fees it receives. */
export function AskContributionDialog({
  unit,
  schools,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  schools: readonly UnitOfFoundation[];
  today: string;
  onSaved: (contribution: Contribution) => void;
  onClose: () => void;
}) {
  const [how, setHow] = useState<How>("fixed");
  const [amount, setAmount] = useState(0);
  const now = monthOf(today);
  return (
    <FormDialog
      title={m.acc_due_ask()}
      description={m.acc_due_ask_about()}
      submit={m.acc_due_ask()}
      send={(key, form) => {
        const share = how === "share" ? shareOf(formText(form, "share")) : 0;
        if (share === undefined) throw new FormError(m.acc_due_percent_wrong());
        if (how === "fixed" && !amount) throw new FormError(m.acc_no_amount());
        return transfersApi.ask(unit, key, {
          schoolId: formText(form, "schoolId"),
          name: formText(form, "name"),
          amount: how === "fixed" ? amount : 0,
          share,
          firstMonth: `${formText(form, "firstMonth")}-01`,
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.acc_due_school()} error={errors.schoolId}>
            <SearchSelect
              name="schoolId"
              required
              placeholder={m.acc_move_pick()}
              options={schools.map(({ id, name }) => ({ value: id, label: name }))}
            />
          </Field>
          <Field label={m.acc_due_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={100}
              pattern=".*\S.*"
              placeholder={m.acc_due_example()}
            />
          </Field>
          <Segmented<How>
            fill
            label={m.acc_due_how()}
            value={how}
            onChange={(next) => {
              changed();
              setHow(next);
            }}
            options={[
              { value: "fixed", label: m.acc_due_fixed() },
              { value: "share", label: m.acc_due_share() },
            ]}
          />
          {how === "fixed" ? (
            <Field key="fixed" label={m.acc_amount()} error={errors.amount}>
              <RupiahInput
                name="amount"
                required
                value={amount}
                onValueChange={(next) => {
                  changed();
                  setAmount(next);
                }}
              />
            </Field>
          ) : (
            <Field
              key="share"
              label={m.acc_due_percent()}
              hint={m.acc_due_percent_hint()}
              error={errors.share}
            >
              <Input
                name="share"
                required
                inputMode="decimal"
                pattern="\d{1,3}([.,]\d{1,2})?"
                title={m.acc_due_percent_wrong()}
                placeholder="2,5"
                className="tabular"
              />
            </Field>
          )}
          <Field label={m.acc_due_first()} error={errors.firstMonth}>
            <Select
              name="firstMonth"
              required
              defaultValue={now}
              options={monthsBetween(moveMonth(now, -5), moveMonth(now, 2)).map((value) => ({
                value,
                label: formatCalendarMonth(value),
              }))}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
