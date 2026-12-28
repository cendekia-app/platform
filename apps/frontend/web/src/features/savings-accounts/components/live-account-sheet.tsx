import type { SavingsAccount } from "@cendekia/api-client/finance";
import { formatDate, formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import { DetailHeader, FactGrid } from "@cendekia/ui/components/detail-header";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { Notice } from "@cendekia/ui/components/notice";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tag } from "@cendekia/ui/components/tag";
import { CaretDownIcon, PrinterIcon } from "@phosphor-icons/react";
import { useInfiniteQuery, useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { openPdf } from "~/lib/open-pdf";
import { presetPeriod, type Period } from "~/lib/period";

import type { AccountCommands } from "../model/live-actions";
import type {
  LookupAccount,
  SavingsAccountsRepository,
} from "../model/savings-accounts-repository";
import { AccountActions } from "./account-actions";
import { AccountStatusBadge, formatSignedRupiah } from "./account-status-badge";
import { PassbookDates } from "./passbook-dates";

const movementName = {
  deposit: m.savings_accounts_deposit,
  deduction: m.savings_accounts_deduction,
  withdrawal: m.savings_accounts_withdrawal,
  payout: m.savings_accounts_payout,
  correction_reversal: m.savings_accounts_correction_reversal,
  correction_replacement: m.savings_accounts_correction_replacement,
  migration: m.savings_accounts_migration,
  other: m.savings_accounts_other,
};
const channelName = {
  collective: m.savings_accounts_via_collective,
  teller: m.savings_accounts_via_teller,
};

const day = (value: string) => formatDate(new Date(value), { month: "short" });

/** One student's passbook: what the account holds, what moved it, and what this person may do with it. */
export function LiveAccountSheet({
  repository,
  unitId,
  account,
  onClose,
}: {
  repository: SavingsAccountsRepository;
  unitId?: string;
  account: LookupAccount;
  onClose: () => void;
}) {
  const { commands, rights } = repository;
  const detail = useQuery({
    queryKey: ["savings-accounts", "detail", unitId, account.id],
    queryFn: async () => {
      const found = await repository.getAccount(account.id, unitId);
      if (!found) throw new Error();
      return found;
    },
    gcTime: 0,
  });
  // The row already names the student, so the sheet never opens on an empty header.
  const shown = detail.data ?? account;
  const current = detail.data?.detail;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{m.savings_accounts_sheet_title()}</SheetTitle>
        </SheetHeader>
        <SheetBody className="@container flex flex-col gap-5">
          <DetailHeader
            visual={<Avatar aria-hidden="true" name={shown.name} size="xl" />}
            title={shown.name}
            status={shown.status && <AccountStatusBadge status={shown.status} />}
            facts={
              account.classCode !== "—" && (
                <Tag>{m.savings_accounts_class_tag({ code: account.classCode })}</Tag>
              )
            }
            figureLabel={m.savings_accounts_col_balance()}
            figure={formatRupiah(shown.balance)}
          />
          {detail.isError ? (
            <ListError
              message={m.savings_accounts_lookup_error()}
              onRetry={() => void detail.refetch()}
            />
          ) : detail.isPending ? (
            <ListLoading rows={4} columns={2} />
          ) : (
            <>
              {shown.frozenReason && (
                <Notice tone="warning" title={m.savings_accounts_frozen_now()}>
                  {shown.frozenReason}
                </Notice>
              )}
              {current && <Facts account={current} />}
              {commands && <Movements commands={commands} id={account.id} unitId={unitId} />}
            </>
          )}
        </SheetBody>
        {commands && rights && current && (
          <SheetFooter>
            <AccountActions
              commands={commands}
              rights={rights}
              account={current}
              name={shown.name}
              unitId={unitId}
            />
            {rights.passbook && (
              <PrintPassbook
                commands={commands}
                id={account.id}
                name={shown.name}
                unitId={unitId}
              />
            )}
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

function Facts({ account }: { account: SavingsAccount }) {
  const { card, openedOn, closedOn, pendingAmount } = account;
  return (
    <FactGrid
      items={[
        {
          label: m.savings_accounts_pending(),
          value:
            pendingAmount === undefined
              ? m.savings_movement_pending()
              : formatRupiah(pendingAmount),
        },
        {
          label: m.savings_accounts_card_title(),
          value:
            card?.status === "active"
              ? m.savings_accounts_status_active()
              : card
                ? m.savings_accounts_card_blocked()
                : m.savings_accounts_card_none(),
        },
        ...(openedOn ? [{ label: m.savings_accounts_opened_on(), value: day(openedOn) }] : []),
        ...(closedOn ? [{ label: m.savings_accounts_closed_on(), value: day(closedOn) }] : []),
      ]}
    />
  );
}

function Movements({
  commands,
  id,
  unitId,
}: {
  commands: AccountCommands;
  id: string;
  unitId?: string;
}) {
  const history = useInfiniteQuery({
    queryKey: ["savings-accounts", "movements", unitId, id],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => commands.history(id, pageParam, unitId),
    getNextPageParam: (last) => last.nextCursor,
  });
  const items = history.data?.pages.flatMap((page) => page.items) ?? [];
  return (
    <section>
      <h2 className="text-sm font-medium">{m.savings_accounts_movements()}</h2>
      {!history.data ? (
        history.isError ? (
          <ListError onRetry={() => void history.refetch()} />
        ) : (
          <ListLoading rows={3} columns={2} />
        )
      ) : items.length ? (
        <DataList
          className="-mx-4 mt-1"
          columns={[
            { label: m.savings_accounts_history_desc(), main: true },
            {
              label: m.savings_accounts_history_amount(),
              width: "w-28",
              align: "right",
              strong: true,
            },
            { label: m.savings_accounts_col_balance(), width: "w-28", align: "right" },
          ]}
          rows={items.map((row) => ({
            key: row.id,
            cells: [
              <span key="kind" className="min-w-0">
                <span className="block truncate">
                  {movementName[row.kind]()}
                  {row.channel && ` ${channelName[row.channel]()}`}
                </span>
                <span className="block truncate text-xs font-normal text-muted-foreground">
                  {[day(row.postedOn), row.recordedByName].filter(Boolean).join(", ")}
                </span>
                {row.receiptNumber && (
                  <span className="block truncate text-xs font-normal text-muted-foreground">
                    {row.receiptNumber}
                  </span>
                )}
              </span>,
              formatSignedRupiah(row.amount),
              formatRupiah(row.balanceAfter),
            ],
          }))}
        />
      ) : (
        <EmptyState title={m.savings_accounts_empty_moves()} />
      )}
      {history.hasNextPage && (
        <div className="flex justify-center">
          <Button
            variant="ghost"
            loading={history.isFetchingNextPage}
            onClick={() => void history.fetchNextPage()}
          >
            {m.sr_more()}
          </Button>
        </div>
      )}
    </section>
  );
}

function PrintPassbook({
  commands,
  id,
  name,
  unitId,
}: {
  commands: AccountCommands;
  id: string;
  name: string;
  unitId?: string;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [picking, setPicking] = useState(false);
  const print = useMutation({
    mutationFn: async ({ from, to }: Period) =>
      openPdf(await commands.passbook(id, from, to, unitId), `tabungan-${name}.pdf`),
    onSuccess: () => setPicking(false),
  });
  return (
    <>
      <Menu>
        <MenuTrigger asChild>
          <Button variant="primary" className="sm:ml-auto" loading={print.isPending}>
            <PrinterIcon aria-hidden />
            {m.savings_accounts_print_full()}
            <CaretDownIcon aria-hidden className="-mr-1" />
          </Button>
        </MenuTrigger>
        <MenuContent align="end">
          <MenuItem onSelect={() => print.mutate(presetPeriod("month", today))}>
            {m.sr_this_month()}
          </MenuItem>
          <MenuItem onSelect={() => print.mutate(presetPeriod("last_month", today))}>
            {m.sr_last_month()}
          </MenuItem>
          <MenuItem onSelect={() => print.mutate(presetPeriod("school_year", today))}>
            {m.sr_school_year()}
          </MenuItem>
          <MenuItem onSelect={() => setPicking(true)}>{m.sr_pick_dates()}</MenuItem>
        </MenuContent>
      </Menu>
      {picking && (
        <PassbookDates
          today={today}
          printing={print.isPending}
          onPrint={print.mutate}
          onClose={() => setPicking(false)}
        />
      )}
    </>
  );
}
