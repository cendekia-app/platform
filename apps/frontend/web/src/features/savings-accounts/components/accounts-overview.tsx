import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Cell, Table } from "@cendekia/ui/components/table";
import { BanknotesIcon, LockClosedIcon, UsersIcon } from "@heroicons/react/24/outline";
import { useMemo } from "react";

import { Money } from "~/components/dashboard/money";
import { Steps } from "~/components/display/steps";

import {
  groupActiveByClass,
  totalActiveBalance,
  isLowBalance,
  LOW_BALANCE_THRESHOLD,
  type AccountRecord,
} from "../model/savings-accounts-repository";

const usersIcon = <UsersIcon />;
const banknotesIcon = <BanknotesIcon />;
const lockIcon = <LockClosedIcon />;

export function AccountsOverview({
  rows,
  updatedAt,
}: {
  rows: readonly AccountRecord[];
  updatedAt: string;
}) {
  const active = useMemo(() => rows.filter((a) => a.status === "active"), [rows]);
  const totalBalance = useMemo(() => totalActiveBalance(rows), [rows]);
  const lowCount = useMemo(() => active.filter((a) => isLowBalance(a)).length, [active]);
  const byClass = useMemo(() => groupActiveByClass(rows), [rows]);

  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_accounts()}
        meta={[m.savings_accounts_updated({ time: updatedAt }), m.savings_accounts_closing_meta()]}
      />
      <Block>
        <FigureStrip
          items={[
            {
              label: m.savings_accounts_overview_total(),
              value: <Money value={totalBalance} size="lg" />,
              foot: m.savings_accounts_overview_active_count({ count: active.length }),
            },
            {
              label: m.savings_accounts_overview_low(),
              value: lowCount,
              foot: m.savings_accounts_overview_below({
                amount: formatRupiah(LOW_BALANCE_THRESHOLD),
              }),
            },
            {
              label: m.savings_accounts_overview_diff(),
              value: <Money value={0} size="lg" />,
              foot: m.savings_accounts_overview_matched(),
            },
            {
              label: m.savings_accounts_overview_inactive(),
              value: rows.length - active.length,
              foot: m.savings_accounts_overview_inactive_hint(),
            },
          ]}
        />
      </Block>
      <Block className="grid gap-3 @5xl:grid-cols-12">
        <Card className="@5xl:col-span-8">
          <CardHeader icon={usersIcon} title={m.savings_accounts_overview_by_class()} />
          <Table
            minWidth="min-w-md"
            caption={m.savings_accounts_overview_by_class()}
            columns={[
              { label: m.savings_accounts_overview_col_class() },
              { label: m.savings_accounts_overview_col_accounts(), align: "right" },
              { label: m.savings_accounts_overview_col_low(), align: "right" },
              { label: m.savings_accounts_overview_col_avg(), align: "right" },
              { label: m.savings_accounts_col_balance(), align: "right" },
            ]}
          >
            {byClass.map((group) => (
              <tr key={group.classCode}>
                <Cell strong>{group.classCode}</Cell>
                <Cell align="right">{group.count}</Cell>
                <Cell align="right" warn={group.lowCount > 0}>
                  {group.lowCount || "—"}
                </Cell>
                <Cell align="right" muted>
                  {formatRupiah(group.averageBalance)}
                </Cell>
                <Cell align="right" strong>
                  {formatRupiah(group.totalBalance)}
                </Cell>
              </tr>
            ))}
          </Table>
        </Card>
        <CashClosing />
      </Block>
    </Page>
  );
}

function CashClosing() {
  return (
    <div className="flex flex-col gap-3 @5xl:col-span-4">
      <Card>
        <CardHeader
          icon={banknotesIcon}
          title={m.savings_accounts_overview_cash_title()}
          description={m.savings_accounts_overview_cash_desc()}
        />
        <CardBody>
          <dl className="grid grid-cols-2 gap-y-2 text-sm">
            <dt className="text-muted-foreground">{m.savings_accounts_overview_deposits()}</dt>
            <dd className="text-right tabular">{formatRupiah(1185000)}</dd>
            <dt className="text-muted-foreground">{m.savings_accounts_overview_withdrawals()}</dt>
            <dd className="text-right tabular">{formatRupiah(240000)}</dd>
            <dt className="text-muted-foreground">{m.savings_accounts_overview_physical()}</dt>
            <dd className="text-right tabular">{formatRupiah(945000)}</dd>
            <dt className="font-medium">{m.savings_accounts_overview_variance()}</dt>
            <dd className="text-right font-medium tabular">{formatRupiah(0)}</dd>
          </dl>
        </CardBody>
      </Card>
      <Card>
        <CardHeader icon={lockIcon} title={m.savings_accounts_overview_closing()} />
        <CardBody>
          <Steps
            orientation="vertical"
            items={[
              {
                label: m.savings_accounts_overview_step_cash(),
                sub: m.savings_accounts_overview_step_cash_sub(),
                state: "now",
              },
              {
                label: m.savings_accounts_overview_step_bank(),
                sub: m.savings_accounts_overview_step_bank_sub(),
                state: "next",
              },
              { label: m.savings_accounts_overview_step_approve(), state: "next" },
            ]}
          />
        </CardBody>
      </Card>
    </div>
  );
}
