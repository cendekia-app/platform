import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardContent, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Tag } from "@cendekia/ui/components/tag";
import { useState, type FormEvent } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";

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
