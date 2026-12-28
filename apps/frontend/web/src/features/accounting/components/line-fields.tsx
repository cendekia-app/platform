import type { BookAccount, BookFund } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { TrashIcon } from "@phosphor-icons/react";

import { accountOptions, normalSide, type DraftLine, type DraftSide } from "../model/entry";
import { fundOptions } from "./entry-fields";

const other = (side: DraftSide): DraftSide => (side === "debit" ? "credit" : "debit");

/**
 * One line of an entry. The opening balance asks whether a line adds to what the school owns or owes instead of naming a
 * side, because accumulated depreciation is the one account that takes away.
 */
export function LineFields({
  line,
  number,
  accounts,
  funds,
  opening,
  onChange,
  onRemove,
}: {
  line: DraftLine;
  number: number;
  accounts: readonly BookAccount[];
  funds: readonly BookFund[];
  opening: boolean;
  onChange: (line: DraftLine) => void;
  onRemove?: () => void;
}) {
  const account = accounts.find(({ id }) => id === line.accountId);
  const grows = account ? normalSide(account) : "debit";
  const options: { value: DraftSide; label: string }[] = opening
    ? [
        { value: grows, label: m.acc_adds() },
        { value: other(grows), label: m.acc_takes() },
      ]
    : [
        { value: "debit", label: m.acc_debit() },
        { value: "credit", label: m.acc_credit() },
      ];
  return (
    <li
      aria-label={m.acc_line_number({ number })}
      className="grid gap-3 rounded-lg p-4 shadow-control sm:grid-cols-2"
    >
      <Field label={m.acc_account()}>
        <SearchSelect
          options={accountOptions(accounts)}
          placeholder={m.acc_pick_account()}
          value={line.accountId}
          onValueChange={(accountId) => {
            const next = accounts.find(({ id }) => id === accountId);
            onChange({
              ...line,
              accountId,
              side: opening && next ? normalSide(next) : line.side,
            });
          }}
        />
      </Field>
      <Field label={m.acc_fund()}>
        <Select
          options={fundOptions(funds)}
          value={line.fundId}
          onValueChange={(fundId) => onChange({ ...line, fundId })}
        />
      </Field>
      <Segmented<DraftSide>
        fill
        className="self-end"
        label={m.acc_side()}
        value={line.side}
        onChange={(side) => onChange({ ...line, side })}
        options={options}
      />
      <div className="flex items-end gap-2">
        <Field label={m.acc_amount()} className="min-w-0 flex-1">
          <RupiahInput
            value={line.amount}
            onValueChange={(amount) => onChange({ ...line, amount })}
          />
        </Field>
        {onRemove && (
          <Button
            variant="ghost"
            size="icon"
            aria-label={m.acc_line_remove({ number })}
            onClick={onRemove}
          >
            <TrashIcon aria-hidden />
          </Button>
        )}
      </div>
    </li>
  );
}
