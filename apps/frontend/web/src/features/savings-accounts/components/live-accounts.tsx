import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, NameCell } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PlusIcon, PrinterIcon } from "@phosphor-icons/react";
import { useMutation, useQuery, type UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { refusalOf } from "~/api/errors";
import { Pagination } from "~/components/data-grid/pagination";
import { useClassScope } from "~/hooks";
import { openPdf } from "~/lib/open-pdf";

import type {
  AccountStatus,
  LookupAccount,
  SavingsAccountsRepository,
} from "../model/savings-accounts-repository";
import { AccountStatusBadge, accountStatusLabel } from "./account-status-badge";
import { LiveAccountSheet } from "./live-account-sheet";
import { OpenAccount } from "./open-account";

const pageSize = 20;
const statuses: AccountStatus[] = ["active", "frozen", "closed"];
type Group = { id: string; name: string };
type Props = { repository: SavingsAccountsRepository; unitId?: string };

/** The unit's savings accounts: find a student, open the passbook, act on the account from there. */
export function LiveAccounts(props: Props) {
  const { classGroupId, className } = useClassScope();
  return (
    <Accounts
      key={JSON.stringify([props.unitId, classGroupId])}
      {...props}
      group={classGroupId ? { id: classGroupId, name: className ?? "" } : undefined}
    />
  );
}

/** What the treasurer can do from the loaded list: open an account, and print the cards of the chosen class. */
function actionsFor(
  { commands, rights }: SavingsAccountsRepository,
  group: Group | undefined,
  accounts: LookupAccount[] | null | undefined,
) {
  if (!commands || !rights?.treasurer || !accounts) return {};
  return { create: rights.create, print: rights.sheet && accounts.length ? group : undefined };
}

function Accounts({ repository, unitId, group }: Props & { group?: Group }) {
  const { commands } = repository;
  const [opened, setOpened] = useState<LookupAccount>();
  const [creating, setCreating] = useState(false);
  const list = useQuery({
    queryKey: ["savings-accounts", "live", unitId ?? null, group?.id ?? null],
    queryFn: () => repository.listLive?.(unitId ?? null, group?.id ?? null) ?? null,
  });
  const cards = useMutation({
    mutationFn: async (selected: Group) => {
      if (!commands) return;
      openPdf(await commands.sheet(selected.id, unitId), `kartu-${selected.name}.pdf`);
    },
  });
  if (list.error && refusalOf(list.error) === "forbidden")
    return (
      <Page>
        <PageHeader title={m.nav_accounts()} />
        <EmptyState
          title={m.status_forbidden_title()}
          description={m.status_forbidden_description()}
        />
      </Page>
    );
  const { create, print } = actionsFor(repository, group, list.data);
  return (
    <Page>
      <PageHeader
        title={m.nav_accounts()}
        actions={
          create || print ? (
            <>
              {print && (
                <Button loading={cards.isPending} onClick={() => cards.mutate(print)}>
                  <PrinterIcon aria-hidden />
                  {m.savings_accounts_sheet({ name: print.name })}
                </Button>
              )}
              {create && (
                <Button variant="primary" onClick={() => setCreating(true)}>
                  <PlusIcon aria-hidden />
                  {m.savings_accounts_new()}
                </Button>
              )}
            </>
          ) : undefined
        }
      />
      <Block>
        <Card>
          <AccountsState list={list} onOpen={setOpened} />
        </Card>
      </Block>
      {opened && (
        <LiveAccountSheet
          key={opened.id}
          repository={repository}
          unitId={unitId}
          account={opened}
          onClose={() => setOpened(undefined)}
        />
      )}
      {creating && commands && (
        <OpenAccount
          commands={commands}
          unitId={unitId}
          accounts={list.data ?? []}
          onClose={() => setCreating(false)}
          onOpen={(account) => {
            setCreating(false);
            setOpened(account);
          }}
        />
      )}
    </Page>
  );
}

function AccountsState({
  list,
  onOpen,
}: {
  list: UseQueryResult<LookupAccount[] | null>;
  onOpen: (account: LookupAccount) => void;
}) {
  return list.isPending ? (
    <ListLoading />
  ) : list.isError ? (
    <ListError onRetry={() => void list.refetch()} />
  ) : !list.data ? (
    <EmptyState
      className="py-10"
      title={m.savings_accounts_unavailable()}
      description={m.savings_accounts_unavailable_hint()}
    />
  ) : (
    <AccountsList rows={list.data} onOpen={onOpen} />
  );
}

const statusOf = (account: LookupAccount) => account.status ?? "active";

function AccountsList({
  rows,
  onOpen,
}: {
  rows: LookupAccount[];
  onOpen: (account: LookupAccount) => void;
}) {
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState<AccountStatus>("active");
  const [page, setPage] = useState(1);
  const term = search.trim().toLowerCase();
  const found = rows.filter((row) => `${row.name} ${row.classCode}`.toLowerCase().includes(term));
  const shown = found.filter((row) => statusOf(row) === status);
  const pages = Math.max(1, Math.ceil(shown.length / pageSize));
  const current = Math.min(page, pages);
  const visible = shown.slice((current - 1) * pageSize, current * pageSize);
  if (!rows.length)
    return (
      <EmptyState
        className="py-10"
        title={m.savings_accounts_empty()}
        description={m.savings_accounts_empty_hint()}
      />
    );
  return (
    <>
      <Toolbar
        inset
        search={search}
        onSearch={(value) => {
          setSearch(value);
          setPage(1);
        }}
        placeholder={m.savings_accounts_live_search()}
        status={{
          label: m.savings_accounts_status_label(),
          value: status,
          onChange: (next: AccountStatus) => {
            setStatus(next);
            setPage(1);
          },
          options: statuses.map((value) => ({
            value,
            label: accountStatusLabel(value),
            // Counts follow the search, so a match under another status is never missed.
            count: found.filter((row) => statusOf(row) === value).length,
          })),
        }}
      />
      {visible.length ? (
        <DataList
          columns={[
            { label: m.savings_accounts_col_student(), main: true },
            { label: m.savings_accounts_col_class(), width: "w-20", hide: "@md" },
            { label: m.savings_accounts_col_status(), width: "w-20", hide: "@xl" },
            {
              label: m.savings_accounts_col_balance(),
              width: "w-32",
              align: "right",
              strong: true,
            },
          ]}
          rows={visible.map((row) => ({
            key: row.id,
            focusKey: `account-${row.id}`,
            onClick: () => onOpen(row),
            cells: [
              <NameCell key="name" name={row.name} size="sm" />,
              row.classCode,
              <AccountStatusBadge key="status" status={statusOf(row)} />,
              formatRupiah(row.balance),
            ],
          }))}
        />
      ) : (
        <EmptyState
          className="py-10"
          title={m.savings_accounts_empty_title()}
          description={term ? m.savings_accounts_empty_search({ query: search.trim() }) : undefined}
        />
      )}
      {pages > 1 && (
        <Pagination
          label={m.nav_accounts()}
          className="flex-wrap"
          page={current}
          pages={pages}
          total={shown.length}
          shown={visible.length}
          onPage={setPage}
        />
      )}
    </>
  );
}
