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
import { Block, Page, PageHeader } from "~/components/page/page";
import { ErrorState } from "~/components/states/error-state";
import { useClassScope } from "~/hooks";

import type {
  LookupAccount,
  SavingsAccountsRepository,
} from "../model/savings-accounts-repository";
import { AccountStatusBadge } from "./account-status-badge";

export function AccountsLiveLookup({
  repository,
  unitId,
}: {
  repository: SavingsAccountsRepository;
  unitId?: string;
}) {
  const [accountId, setAccountId] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [account, setAccount] = useState<LookupAccount | null>(null);
  const { classGroupId } = useClassScope();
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

  const handleLookup = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmed = accountId.trim();
    if (!trimmed) return;
    setLoading(true);
    setError(null);
    try {
      const found = await repository.getAccount(trimmed, unitId);
      if (!found) {
        setAccount(null);
        setError(m.savings_accounts_lookup_error());
      } else {
        setAccount(found);
      }
    } catch {
      setAccount(null);
      setError(m.savings_accounts_lookup_error());
    } finally {
      setLoading(false);
    }
  };

  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_accounts()} />
      <Block>
        <Card className="p-5 text-sm text-muted-foreground">{m.savings_accounts_live()}</Card>
      </Block>
      {repository.listLive && (
        <Block>
          <LiveList
            rows={list.data}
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
            <form onSubmit={(e) => void handleLookup(e)} className="flex flex-wrap items-end gap-3">
              <div className="min-w-56 flex-1">
                <Field label={m.savings_accounts_lookup_label()} error={error ?? undefined}>
                  <Input
                    value={accountId}
                    placeholder={m.savings_accounts_lookup_placeholder()}
                    onChange={(e) => {
                      setAccountId(e.target.value);
                      if (error) setError(null);
                    }}
                  />
                </Field>
              </div>
              <Button type="submit" disabled={loading || !accountId.trim()}>
                {loading ? m.savings_accounts_lookup_loading() : m.savings_accounts_lookup_submit()}
              </Button>
            </form>

            {account && (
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
                  <div className="text-xs text-muted-foreground">
                    {m.savings_accounts_col_balance()}
                  </div>
                  <div className="text-xl font-semibold tabular">
                    {formatRupiah(account.balance)}
                  </div>
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      </Block>
    </Page>
  );
}

function LiveList({
  rows,
  loading,
  error,
  onRetry,
}: {
  rows: LookupAccount[] | null | undefined;
  loading: boolean;
  error: boolean;
  onRetry: () => void;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.savings_accounts_title()}</CardTitle>
      </CardHeader>
      <CardContent>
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
        ) : rows.length === 0 ? (
          <EmptyState
            title={m.savings_accounts_empty()}
            description={m.savings_accounts_empty_hint()}
          />
        ) : (
          <table className="w-full text-sm">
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
              {rows.map((a) => (
                <tr key={a.id}>
                  <td className="py-1.5 font-medium">{a.name}</td>
                  <td>{a.classCode}</td>
                  <td>{a.status && <AccountStatusBadge status={a.status} />}</td>
                  <td className="text-right tabular">{formatRupiah(a.balance)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </CardContent>
    </Card>
  );
}
