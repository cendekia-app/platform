import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardContent, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Tag } from "@cendekia/ui/components/tag";
import { useQuery } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";

import { refusalOf } from "~/api/errors";
import { Pagination } from "~/components/data-grid/pagination";
import { Block, Page, PageHeader } from "~/components/page/page";
import { ErrorState } from "~/components/states/error-state";
import { useClassScope } from "~/hooks";

import type {
  LookupAccount,
  SavingsAccountsRepository,
} from "../model/savings-accounts-repository";
import { AccountDetail, OpenAccount } from "./account-detail";
import { AccountStatusBadge } from "./account-status-badge";

export function AccountsLiveLookup({
  repository,
  unitId,
}: {
  repository: SavingsAccountsRepository;
  unitId?: string;
}) {
  const { classGroupId } = useClassScope();
  return (
    <Lookup
      key={JSON.stringify([unitId, classGroupId])}
      repository={repository}
      unitId={unitId}
      classGroupId={classGroupId}
    />
  );
}
function Lookup({
  repository,
  unitId,
  classGroupId,
}: {
  repository: SavingsAccountsRepository;
  unitId?: string;
  classGroupId: string | null;
}) {
  const { accountId, edit, open, account, error, loading } = useAccountLookup(
    repository,
    unitId,
    classGroupId,
  );
  const list = useQuery({
    queryKey: ["savings-accounts", "live", unitId ?? null, classGroupId],
    queryFn: () => repository.listLive?.(unitId ?? null, classGroupId) ?? null,
    enabled: !!repository.listLive,
  });
  if (list.error && refusalOf(list.error) === "forbidden") {
    return (
      <Page>
        <PageHeader title={m.nav_accounts()} />
        <EmptyState
          title={m.status_forbidden_title()}
          description={m.status_forbidden_description()}
        />
      </Page>
    );
  }

  const handleLookup = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (accountId.trim()) open(accountId.trim());
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_accounts()} />
      <Block>
        <Card className="p-5 text-sm text-muted-foreground">{m.savings_accounts_live()}</Card>
      </Block>
      {repository.commands && repository.rights?.create && repository.rights.treasurer && (
        <Block>
          <OpenAccount commands={repository.commands} unit={unitId} onOpen={open} />
        </Block>
      )}
      {repository.listLive && (
        <Block>
          <LiveList
            rows={list.data}
            onOpen={open}
            loading={list.isPending}
            error={list.isError}
            onRetry={() => void list.refetch()}
          />
        </Block>
      )}
      <Block>
        <Card>
          <CardHeader>
            <CardTitle>{m.savings_accounts_lookup_title()}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <form
              id="lookup"
              tabIndex={-1}
              onSubmit={handleLookup}
              className="flex flex-wrap items-end gap-3"
            >
              <div className="min-w-56 flex-1">
                <Field label={m.savings_accounts_lookup_label()} error={error}>
                  <Input
                    value={accountId}
                    placeholder={m.savings_accounts_lookup_placeholder()}
                    onChange={(e) => edit(e.target.value)}
                  />
                </Field>
              </div>
              <Button type="submit" disabled={loading || !accountId.trim()}>
                {loading ? m.savings_accounts_lookup_loading() : m.savings_accounts_lookup_submit()}
              </Button>
            </form>

            {account && <AccountSummary account={account} />}
            {repository.commands && account?.detail && (
              <AccountDetail
                commands={repository.commands}
                key={account.id}
                unit={unitId}
                account={account.detail}
                rights={repository.rights}
              />
            )}
          </CardContent>
        </Card>
      </Block>
    </Page>
  );
}

function LiveList({
  rows,
  onOpen,
  loading,
  error,
  onRetry,
}: {
  onOpen: (id: string) => void;
  rows: LookupAccount[] | null | undefined;
  loading: boolean;
  error: boolean;
  onRetry: () => void;
}) {
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const term = search.trim().toLowerCase();
  const results =
    rows?.filter((a) => [a.name, a.nis, a.classCode].some((x) => x.toLowerCase().includes(term))) ??
    [];
  const pages = Math.max(1, Math.ceil(results.length / 10));
  const current = Math.min(page, pages);
  const visible = results.slice((current - 1) * 10, current * 10);
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.savings_accounts_title()}</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <Field label={m.savings_accounts_live_search()}>
          <Input
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setPage(1);
            }}
          />
        </Field>
        {loading ? (
          <output className="block text-sm text-muted-foreground">
            {m.savings_accounts_lookup_loading()}
          </output>
        ) : error ? (
          <ErrorState onRetry={onRetry} />
        ) : rows === null || rows === undefined ? (
          <EmptyState
            title={m.savings_accounts_unavailable()}
            description={m.savings_accounts_unavailable_hint()}
          />
        ) : results.length === 0 ? (
          <EmptyState
            title={term ? m.savings_accounts_empty_title() : m.savings_accounts_empty()}
            description={
              term
                ? m.savings_accounts_empty_search({ query: search.trim() })
                : m.savings_accounts_empty_hint()
            }
          />
        ) : (
          <>
            <table className="w-full table-fixed text-sm">
              <caption className="sr-only">{m.savings_accounts_title()}</caption>
              <thead>
                <tr className="text-left text-xs text-muted-foreground">
                  <th scope="col">{m.savings_accounts_col_student()}</th>
                  <th scope="col">{m.savings_accounts_col_class()}</th>
                  <th scope="col">{m.savings_accounts_col_status()}</th>
                  <th scope="col" className="text-right">
                    {m.savings_accounts_col_balance()}
                  </th>
                </tr>
              </thead>
              <tbody>
                {visible.map((a) => (
                  <tr key={a.id}>
                    <td className="py-1.5 pr-2 font-medium">
                      <button
                        type="button"
                        className="min-h-11 text-left underline"
                        onClick={() => {
                          onOpen(a.id);
                          document.getElementById("lookup")?.focus();
                        }}
                      >
                        {a.name}
                      </button>
                    </td>
                    <td>{a.classCode}</td>
                    <td>{a.status && <AccountStatusBadge status={a.status} />}</td>
                    <td className="text-right tabular">{formatRupiah(a.balance)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
            <Pagination
              label={m.nav_accounts()}
              className="flex-wrap"
              page={current}
              pages={pages}
              total={results.length}
              shown={visible.length}
              onPage={setPage}
            />
          </>
        )}
      </CardContent>
    </Card>
  );
}

function AccountSummary({ account }: { account: LookupAccount }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-4 rounded-xl bg-subtle p-4">
      <div className="min-w-0 space-y-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-semibold text-foreground">{account.name}</span>
          {account.status && <AccountStatusBadge status={account.status} />}
        </div>
        <div className="flex flex-wrap items-center gap-1">
          <Tag>{account.id}</Tag>
          <Tag>{account.nis}</Tag>
        </div>
      </div>
      <div className="text-right">
        <div className="text-xs text-muted-foreground">{m.savings_accounts_col_balance()}</div>
        <div className="text-xl font-semibold tabular">{formatRupiah(account.balance)}</div>
      </div>
    </div>
  );
}

function useAccountLookup(
  repository: SavingsAccountsRepository,
  unitId: string | undefined,
  classGroupId: string | null,
) {
  const [accountId, setAccountId] = useState("");
  const [selected, select] = useState("");
  const detail = useQuery({
    queryKey: ["savings-accounts", "detail", unitId, classGroupId, selected],
    queryFn: () => repository.getAccount(selected, unitId),
    enabled: !!selected,
    retry: false,
    gcTime: 0,
  });
  const loading = detail.isFetching;
  const account = detail.isError ? null : detail.data;
  const error = selected && !loading && !account ? m.savings_accounts_lookup_error() : undefined;
  const open = (id: string) => {
    setAccountId(id);
    if (id === selected) void detail.refetch();
    else select(id);
  };

  function edit(value: string) {
    setAccountId(value);
    select("");
  }
  return { accountId, edit, open, account, error, loading };
}
