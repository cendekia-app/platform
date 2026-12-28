import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useState } from "react";

import { accountOptions, cash, generalFund, usable } from "../model/entry";
import { FundField } from "./entry-fields";
import type { OpenBooks } from "./with-books";

/** The cash or bank account and the fund on which money moves. */
export function usePurse(books: OpenBooks) {
  const accounts = usable(books.accounts).filter(cash);
  const [accountId, setAccount] = useState(accounts.length === 1 ? (accounts[0]?.id ?? "") : "");
  const [fundId, setFund] = useState(() => generalFund(books.funds));
  return { accounts, accountId, setAccount, fundId, setFund };
}

export function PurseFields({
  label,
  books,
  purse,
  errors,
  changed,
}: {
  label: string;
  books: OpenBooks;
  purse: ReturnType<typeof usePurse>;
  errors: Readonly<Record<string, string>>;
  changed: () => void;
}) {
  return (
    <>
      <Field label={label} error={errors.accountId}>
        <SearchSelect
          name="accountId"
          required
          placeholder={m.acc_pick_account()}
          options={accountOptions(purse.accounts)}
          value={purse.accountId}
          onValueChange={(id) => {
            changed();
            purse.setAccount(id);
          }}
        />
      </Field>
      <FundField
        funds={books.funds}
        value={purse.fundId}
        onChange={(id) => {
          changed();
          purse.setFund(id);
        }}
      />
    </>
  );
}
