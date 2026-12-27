import type { BookAccount, BookBudget } from "@cendekia/api-client/accounting";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { useCommand } from "~/components/forms/use-command";

import { budgetGroups, plannedAmounts, type BudgetDraft } from "../model/budget";
import { booksApi, keys } from "./books-api";

/** The plan while somebody types it: nothing is kept until it is saved, and it is saved whole. */
export function useBudgetDraft({
  unit,
  budget,
  accounts,
  onSaved,
}: {
  unit: string;
  budget: BookBudget;
  accounts: readonly BookAccount[];
  onSaved: () => void;
}) {
  const client = useQueryClient();
  const [draft, setDraft] = useState<BudgetDraft>();
  const groups = budgetGroups(accounts, budget, draft);
  const command = useCommand<void, BookBudget>({
    send: () => booksApi.saveBudget(unit, budget.year, budget.version, plannedAmounts(groups)),
    done: (saved) => {
      client.setQueryData(keys.budget(unit, budget.year), saved);
      setDraft(undefined);
      onSaved();
    },
  });
  return {
    groups,
    editing: draft !== undefined,
    changed: !!draft && Object.keys(draft).length > 0,
    busy: command.busy,
    failure: command.failure,
    edit: () => setDraft({}),
    undo: () => {
      command.changed();
      setDraft(undefined);
    },
    plan: (accountId: string, amount: number) => {
      command.changed();
      setDraft((now) => ({ ...now, [accountId]: amount }));
    },
    save: () => command.run(),
  };
}
