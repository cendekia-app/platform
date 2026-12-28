import type { CashDifference, CustodyAccount } from "@cendekia/api-client/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Tag } from "@cendekia/ui/components/tag";
import {
  ArrowsLeftRightIcon,
  BankIcon,
  ClockCounterClockwiseIcon,
  HandCoinsIcon,
  PlusIcon,
  UsersIcon,
  VaultIcon,
  WarningIcon,
} from "@phosphor-icons/react";
import { useState } from "react";

import { Money } from "~/components/dashboard/money";
import { CashWriteState } from "~/components/states/cash-write-state";
import { NotFoundScreen } from "~/components/states/not-found-screen";

import { useAccounts, useCustodyChange, useShortages, useTransfers } from "../hooks/use-custody";
import { BankSheet, SettlementSheet, TransferSheet } from "./custody-forms";
import { ClassCounts, HolderStatus } from "./holder-status";

type Grants = {
  loading?: boolean;
  read: boolean;
  readClassReceipts?: boolean;
  readHandovers?: boolean;
  bank: boolean;
  transfer: boolean;
  settle: boolean;
  handover: boolean;
  history: boolean;
  staffBalances: boolean;
};

const vaultIcon = <VaultIcon />;
const staffIcon = <UsersIcon />;
const handIcon = <HandCoinsIcon />;
const shortageIcon = <WarningIcon />;
const historyIcon = <ClockCounterClockwiseIcon />;

export function CustodyPage({
  unit,
  grants,
  loading = false,
  title = m.cash_title(),
}: {
  unit: string | null;
  grants: Grants;
  loading?: boolean;
  title?: string;
}) {
  if (loading || grants.loading) {
    return (
      <Page>
        <PageHeader title={title} />
        <Block>
          <SkeletonGroup label={m.shell_nav_loading()} className="grid gap-3">
            <Skeleton className="h-40 rounded-xl" />
          </SkeletonGroup>
        </Block>
      </Page>
    );
  }
  if (!unit || !grants.read) return <NotFoundScreen />;
  return <Custody key={unit} unit={unit} grants={grants} title={title} />;
}

function Custody({ unit, grants, title }: { unit: string; grants: Grants; title: string }) {
  const accounts = useAccounts(unit);
  const [form, setForm] = useState<"bank" | "transfer">();
  const rows = accounts.data ?? [];
  const school = rows.filter((account) => account.kind !== "staff");
  const active = school.filter((account) => account.status === "active");
  const canTransfer =
    grants.transfer &&
    active.some((account) => account.kind === "safe") &&
    active.some((account) => account.kind === "bank");
  const actions = (canTransfer || grants.bank) && (
    <>
      {grants.bank && (
        <Button variant={canTransfer ? "secondary" : "primary"} onClick={() => setForm("bank")}>
          <PlusIcon aria-hidden />
          {m.cash_bank_add()}
        </Button>
      )}
      {canTransfer && (
        <Button variant="primary" onClick={() => setForm("transfer")}>
          <ArrowsLeftRightIcon aria-hidden />
          {m.cash_transfer()}
        </Button>
      )}
    </>
  );
  return (
    <Page>
      <PageHeader
        title={title}
        actions={actions && <span className="contents max-sm:hidden">{actions}</span>}
      />
      <Accounts unit={unit} accounts={accounts} school={school} grants={grants} />
      {grants.history && <History unit={unit} />}
      {actions && <ActionDock>{actions}</ActionDock>}
      {form === "bank" && <BankSheet unit={unit} onClose={() => setForm(undefined)} />}
      {form === "transfer" && (
        <TransferSheet unit={unit} accounts={active} onClose={() => setForm(undefined)} />
      )}
    </Page>
  );
}

function Accounts({
  unit,
  accounts,
  school,
  grants,
}: {
  unit: string;
  accounts: ReturnType<typeof useAccounts>;
  school: CustodyAccount[];
  grants: Grants;
}) {
  const rows = accounts.data ?? [];
  const staff = rows.filter((account) => account.kind === "staff");
  if (accounts.isPending)
    return (
      <Block>
        <Skeleton className="h-40 rounded-xl" />
      </Block>
    );
  if (accounts.isError && !accounts.data)
    return (
      <Block>
        <Card>
          <ErrorState onRetry={() => void accounts.refetch()} />
        </Card>
      </Block>
    );
  return (
    <Block className="grid items-start gap-3 @3xl:grid-cols-2">
      {!rows.length && (
        <Card pad>
          <p className="text-sm text-muted-foreground">{m.cash_accounts_empty()}</p>
        </Card>
      )}
      {school.length > 0 && <SchoolMoney rows={school} />}
      {(staff.length > 0 || school.length > 0) && (
        <StaffMoney unit={unit} rows={staff} grants={grants} own={!school.length} />
      )}
      {grants.readClassReceipts && <ClassCounts unit={unit} />}
      {grants.settle && <Shortages unit={unit} />}
    </Block>
  );
}

function SchoolMoney({ rows }: { rows: CustodyAccount[] }) {
  return (
    <Card>
      <CardHeader icon={vaultIcon} title={m.cash_school_money()} />
      <ul className="divide-y px-5 pb-2">
        {rows.map((account) => (
          <li key={account.id} className="flex items-center gap-3 py-3">
            <span
              aria-hidden
              className="grid size-8 shrink-0 place-items-center rounded-lg bg-subtle text-muted-foreground [&_svg]:size-4"
            >
              {account.kind === "safe" ? <VaultIcon /> : <BankIcon />}
            </span>
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-medium">{account.label}</p>
              {(account.bankName || account.status === "closed") && (
                <p className="mt-0.5 flex flex-wrap gap-1">
                  {account.bankName && <Tag>{account.bankName}</Tag>}
                  {account.accountNumberLast4 && (
                    <Tag className="tabular">•••• {account.accountNumberLast4}</Tag>
                  )}
                  {account.status === "closed" && <Tag>{m.savings_accounts_status_closed()}</Tag>}
                </p>
              )}
            </div>
            {account.balance !== undefined && (
              <span className="text-base font-semibold tabular">
                {formatRupiah(account.balance)}
              </span>
            )}
          </li>
        ))}
      </ul>
    </Card>
  );
}

/** What each person still holds. A treasurer sees who, never how much, until the money is counted (0012 BR-002). */
function StaffMoney({
  unit,
  rows,
  grants,
  own,
}: {
  unit: string;
  rows: CustodyAccount[];
  grants: Grants;
  /** The caller sees only the money in their own hands. */
  own: boolean;
}) {
  const [asked, setAsked] = useState<string>();
  const write = useCustodyChange(unit);
  const handed = write.data ? asked : undefined;
  const result =
    write.data && grants.readHandovers ? (
      <HolderStatus unit={unit} id={write.data} linked={!own} />
    ) : write.data ? (
      <output className="text-sm text-muted-foreground">{m.cash_saved()}</output>
    ) : (
      write.error && <CashWriteState write={write} />
    );
  const amount = (account: CustodyAccount) =>
    !grants.staffBalances ? null : account.balance === undefined ? (
      <Badge tone="warning">{m.savings_movement_pending()}</Badge>
    ) : (
      <Money value={account.balance} size={own ? "xl" : "md"} />
    );
  const handOver = (account: CustodyAccount) =>
    grants.handover &&
    // One submission closes the matter for that drawer; its status takes the place of the button.
    handed !== account.id &&
    account.status === "active" &&
    account.balance !== 0 && (
      <Button
        variant={own ? "primary" : "secondary"}
        size={own ? "md" : "sm"}
        className={own ? "max-sm:w-full" : undefined}
        disabled={write.busy}
        aria-label={
          own ? undefined : `${m.cash_hand_over()}, ${account.holderName ?? account.label}`
        }
        onClick={() => {
          setAsked(account.id);
          write.submit({ custodyAccountId: account.id });
        }}
      >
        <HandCoinsIcon aria-hidden />
        {m.cash_hand_over()}
      </Button>
    );
  return (
    <Card>
      <CardHeader
        icon={own ? handIcon : staffIcon}
        title={own ? m.cash_in_hand() : m.cash_staff_money()}
      />
      {own ? (
        rows.map((account) => (
          <div key={account.id} className="flex flex-col items-start gap-4 px-5 pt-1 pb-5">
            <div className="flex flex-col items-start gap-1.5">
              {amount(account)}
              <span className="text-sm text-muted-foreground">
                {account.balance === 0
                  ? m.cash_in_hand_none()
                  : (account.holderName ?? account.label)}
              </span>
            </div>
            {handOver(account)}
          </div>
        ))
      ) : rows.length ? (
        <ul className="divide-y px-5 pb-2">
          {rows.map((account) => (
            <li key={account.id} className="flex flex-wrap items-center gap-3 py-3">
              <Avatar aria-hidden size="md" name={account.holderName ?? account.label} />
              <span className="min-w-24 flex-1 truncate text-sm font-medium">
                {account.holderName ?? account.label}
              </span>
              {amount(account)}
              {handOver(account)}
            </li>
          ))}
        </ul>
      ) : (
        <p className="px-5 pb-5 text-sm text-muted-foreground">{m.cash_staff_money_empty()}</p>
      )}
      {result && <div className="border-t p-4">{result}</div>}
    </Card>
  );
}

function Shortages({ unit }: { unit: string }) {
  const query = useShortages(unit);
  const [open, setOpen] = useState<CashDifference>();
  // Nothing owed is the normal state and needs no card; an open form stays even if a refresh drops its row.
  if (!open && !query.isError && !query.data?.length) return null;
  return (
    <Card>
      <CardHeader icon={shortageIcon} title={m.cash_shortages()} />
      {query.isError ? (
        <ErrorState onRetry={() => void query.refetch()} />
      ) : (
        <ul className="divide-y px-5 pb-2">
          {query.data?.map((row) => (
            <li key={row.id} className="flex flex-wrap items-center gap-3 py-3">
              <div className="min-w-24 flex-1">
                {row.holderName && <p className="truncate text-sm font-medium">{row.holderName}</p>}
                <p className="text-sm text-muted-foreground">
                  {formatDate(new Date(row.businessDate))}
                </p>
              </div>
              <span className="text-base font-semibold text-warning-ink tabular">
                {formatRupiah(row.outstandingAmount)}
              </span>
              <Button size="sm" onClick={() => setOpen(row)}>
                {m.cash_settle()}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {open && <SettlementSheet unit={unit} shortage={open} onClose={() => setOpen(undefined)} />}
    </Card>
  );
}

function History({ unit }: { unit: string }) {
  const query = useTransfers(unit);
  return (
    <Block>
      <Card>
        <CardHeader icon={historyIcon} title={m.cash_transfers()} />
        {query.isPending ? (
          <Skeleton className="m-4 h-16" />
        ) : query.isError ? (
          <ErrorState onRetry={() => void query.refetch()} />
        ) : query.data.length ? (
          <DataList
            columns={[
              { label: m.cash_reference(), main: true },
              { label: m.cash_transfer_kind(), width: "w-28", hide: "@md" },
              { label: m.teller_date(), width: "w-40", hide: "@xl" },
              { label: m.cash_amount(), width: "w-32", align: "right", strong: true },
            ]}
            rows={query.data.map((row) => ({
              key: row.id,
              cells: [
                <span key="reference" className="truncate">
                  {row.reference}
                </span>,
                row.kind === "safe_to_bank" ? m.cash_safe_to_bank() : m.cash_bank_to_safe(),
                formatDate(new Date(row.businessDate)),
                formatRupiah(row.amount),
              ],
            }))}
          />
        ) : (
          <p className="px-5 pb-5 text-sm text-muted-foreground">{m.cash_transfer_none_yet()}</p>
        )}
      </Card>
    </Block>
  );
}
