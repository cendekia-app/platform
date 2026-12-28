import type { BookBudget } from "@cendekia/api-client/accounting";
import { formatRupiah, formatRupiahCompact } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsInteger, useQueryState } from "nuqs";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { LeaveGuard } from "~/components/flow/leave-guard";
import { AskDialog } from "~/components/forms/ask-dialog";

import { booksApi, keys } from "../hooks/books-api";
import { useBudgetDraft } from "../hooks/use-budget-draft";
import type { BudgetAccess } from "../model/access";
import { budgetTable } from "../model/budget";
import { bookYearOf, bookYears, yearName } from "../model/months";
import { BudgetCard } from "./budget-card";
import { WithBooks, type OpenBooks } from "./with-books";

/** The plan of a year beside what was recorded so far (spec 0053, FR-031 and FR-032). */
export function BudgetPage({ unit, can }: { unit: string | null; can: BudgetAccess }) {
  return (
    <WithBooks unit={unit} title={m.nav_budget()} canSetUp={can.setUp}>
      {(books) => unit && <Year {...{ unit, can, books }} />}
    </WithBooks>
  );
}

type Work = ReturnType<typeof useBudgetDraft>;
type Props = { unit: string; can: BudgetAccess; books: OpenBooks };

function Year({ unit, can, books }: Props) {
  const { calendar, today } = books;
  const [wanted, go] = useQueryState("tahun", parseAsInteger);
  // Next year is planned while this one still runs.
  const years = [bookYearOf(calendar, today) + 1, ...bookYears(calendar, today)];
  const year = wanted && years.includes(wanted) ? wanted : bookYearOf(calendar, today);
  const query = useQuery({
    queryKey: keys.budget(unit, year),
    queryFn: () => booksApi.budget(unit, year),
  });
  const picker = (
    <Select
      aria-label={m.acc_book_year()}
      className="@3xl:w-40"
      value={String(year)}
      onValueChange={(value) => void go(Number(value))}
      options={years.map((value) => ({ value: String(value), label: yearName(calendar, value) }))}
    />
  );
  if (!query.data)
    return (
      <Page>
        <PageHeader title={m.nav_budget()} actions={picker} />
        <ListState query={query} explain={errorMessage}>
          {() => null}
        </ListState>
      </Page>
    );
  return <Budget key={year} {...{ unit, can, books, picker }} budget={query.data} />;
}

function Budget({
  unit,
  can,
  books,
  budget,
  picker,
}: Props & { budget: BookBudget; picker: ReactNode }) {
  const client = useQueryClient();
  const [asking, ask] = useState<"approve" | "reopen">();
  const work = useBudgetDraft({
    unit,
    budget,
    accounts: books.accounts,
    onSaved: () => toast.success(m.acc_budget_saved()),
  });
  const draft = budget.state === "draft";
  const filled = budget.planned.length > 0;
  const name = yearName(books.calendar, budget.year);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_budget()}
        actions={
          <>
            {picker}
            {filled && !work.editing && (
              <ExportMenu
                subject={m.acc_export_budget({ year: name.replace("/", "-") })}
                table={() => budgetTable(work.groups)}
              />
            )}
            {!work.editing && (
              <BudgetActions {...{ can, draft, filled }} onEdit={work.edit} onAsk={ask} />
            )}
          </>
        }
      />
      <Block>
        <FigureStrip items={planFigures(work.groups, draft)} />
      </Block>
      {work.groups.map((group) => (
        <Block key={group.kind}>
          <BudgetCard group={group} onPlan={work.editing ? work.plan : undefined} />
        </Block>
      ))}
      {work.editing && <PlanBar work={work} />}
      <LeaveGuard
        active={work.changed}
        moved={false}
        onStay={() => undefined}
        onLeave={work.undo}
        title={m.acc_budget_leave()}
        hint={m.acc_budget_leave_hint()}
      />
      {asking && (
        <Decision
          {...{ unit, budget, name }}
          approve={asking === "approve"}
          onDone={(next, message) => {
            client.setQueryData(keys.budget(unit, budget.year), next);
            ask(undefined);
            toast.success(message);
          }}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}

function planFigures([income, expense]: Work["groups"], draft: boolean) {
  const planned = { income: income?.planned ?? 0, expense: expense?.planned ?? 0 };
  return [
    {
      label: m.acc_plan_income(),
      value: formatRupiah(planned.income),
      foot: m.acc_recorded_so_far({ amount: formatRupiahCompact(income?.actual ?? 0) }),
    },
    {
      label: m.acc_plan_expense(),
      value: formatRupiah(planned.expense),
      foot: m.acc_recorded_so_far({ amount: formatRupiahCompact(expense?.actual ?? 0) }),
    },
    {
      label: m.acc_plan_left(),
      value: formatRupiah(planned.income - planned.expense),
      foot: (
        <Badge tone={draft ? "warning" : "success"}>
          {draft ? m.acc_budget_draft() : m.acc_budget_approved()}
        </Badge>
      ),
    },
  ];
}

function BudgetActions({
  can,
  draft,
  filled,
  onEdit,
  onAsk,
}: {
  can: BudgetAccess;
  draft: boolean;
  filled: boolean;
  onEdit: () => void;
  onAsk: (step: "approve" | "reopen") => void;
}) {
  if (!draft)
    return can.approve && <Button onClick={() => onAsk("reopen")}>{m.acc_budget_reopen()}</Button>;
  return (
    <>
      {can.plan && (
        <Button variant={can.approve ? "secondary" : "primary"} onClick={onEdit}>
          {filled ? m.acc_budget_edit() : m.acc_budget_fill()}
        </Button>
      )}
      {can.approve && filled && (
        <Button variant="primary" onClick={() => onAsk("approve")}>
          {m.acc_budget_approve()}
        </Button>
      )}
    </>
  );
}

/** Keeps saving and undoing in reach while the plan scrolls. */
function PlanBar({ work }: { work: Work }) {
  return (
    <div className="sticky bottom-0 z-20 mt-auto flex flex-wrap items-center gap-3 rounded-xl bg-card px-4 pt-3 pb-safe shadow-overlay sm:px-5">
      <p role={work.failure ? "alert" : undefined} className="min-w-48 flex-1 text-sm">
        {work.failure ? (
          <span className="text-destructive-ink">{work.failure}</span>
        ) : (
          m.acc_budget_typing()
        )}
      </p>
      <div className="flex gap-2 *:flex-1 max-sm:w-full">
        <Button disabled={work.busy} onClick={work.undo}>
          {m.period_cancel()}
        </Button>
        <Button variant="primary" disabled={!work.changed} loading={work.busy} onClick={work.save}>
          {m.acc_budget_save()}
        </Button>
      </div>
    </div>
  );
}

/** Approving the plan of a year, or opening it again. */
function Decision({
  unit,
  budget,
  name,
  approve,
  onDone,
  onClose,
}: {
  unit: string;
  budget: BookBudget;
  name: string;
  approve: boolean;
  onDone: (next: BookBudget, message: string) => void;
  onClose: () => void;
}) {
  return approve ? (
    <AskDialog
      title={m.acc_budget_approve_ask({ year: name })}
      about={m.acc_budget_approve_about()}
      action={m.acc_budget_approve()}
      send={() => booksApi.approveBudget(unit, budget.year, budget.version)}
      onDone={(next) => onDone(next, m.acc_budget_approved_done())}
      onClose={onClose}
    />
  ) : (
    <AskDialog
      title={m.acc_budget_reopen_ask({ year: name })}
      about={m.acc_budget_reopen_about()}
      action={m.acc_budget_reopen()}
      send={() => booksApi.reopenBudget(unit, budget.year, budget.version)}
      onDone={(next) => onDone(next, m.acc_budget_reopened())}
      onClose={onClose}
    />
  );
}
