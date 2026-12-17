import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardContent, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import { GlyphTile } from "@cendekia/ui/components/icon-tile";
import { Cell, Table } from "@cendekia/ui/components/table";
import { Tag } from "@cendekia/ui/components/tag";
import { BanknotesIcon, LockClosedIcon, UsersIcon } from "@heroicons/react/24/outline";
import { useMemo } from "react";

import { Money } from "~/components/dashboard/money";
import { Steps } from "~/components/display/steps";
import { Block, Page, PageHeader } from "~/components/page/page";

import {
  groupActiveByClass,
  isLowBalance,
  LOW_BALANCE_THRESHOLD,
  type AccountRecord,
} from "../model/savings-accounts-repository";

export function AccountsOverview({
  rows,
  updatedAt,
}: {
  rows: readonly AccountRecord[];
  updatedAt: string;
}) {
  const active = useMemo(() => rows.filter((a) => a.status === "active"), [rows]);
  const totalBalance = useMemo(() => active.reduce((sum, a) => sum + a.balance, 0), [active]);
  const lowCount = useMemo(() => active.filter((a) => isLowBalance(a)).length, [active]);
  const byClass = useMemo(() => groupActiveByClass(rows), [rows]);

  const figures = [
    {
      id: "total",
      label: m.savings_accounts_overview_total(),
      value: <Money value={totalBalance} size="lg" />,
      foot: m.savings_accounts_overview_active_count({ count: active.length }),
    },
    {
      id: "low",
      label: m.savings_accounts_overview_low(),
      value: <span className="text-2xl font-semibold tracking-tight tabular">{lowCount}</span>,
      foot: m.savings_accounts_overview_below({ amount: formatRupiah(LOW_BALANCE_THRESHOLD) }),
    },
    {
      id: "diff",
      label: m.savings_accounts_overview_diff(),
      value: <Money value={0} size="lg" />,
      foot: m.savings_accounts_overview_matched(),
    },
    {
      id: "inactive",
      label: m.savings_accounts_overview_inactive(),
      value: (
        <span className="text-2xl font-semibold tracking-tight tabular">
          {rows.length - active.length}
        </span>
      ),
      foot: m.savings_accounts_overview_inactive_hint(),
    },
  ];

  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_accounts()}
        meta={[m.savings_accounts_updated({ time: updatedAt }), m.savings_accounts_closing_meta()]}
      />
      <Block>
        <div className="grid grid-cols-2 gap-3 @4xl:grid-cols-4">
          {figures.map((fig) => (
            <Card key={fig.id} className="p-4 @3xs:p-5">
              <div className="text-sm text-muted-foreground">{fig.label}</div>
              <div className="mt-2">{fig.value}</div>
              <div className="mt-1 text-xs text-muted-foreground">{fig.foot}</div>
            </Card>
          ))}
        </div>
      </Block>
      <Block className="grid gap-3 @5xl:grid-cols-12">
        <Card className="@5xl:col-span-8">
          <OverviewHeading icon={UsersIcon} title={m.savings_accounts_overview_by_class()} />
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
        <OverviewHeading
          icon={BanknotesIcon}
          title={m.savings_accounts_overview_cash_title()}
          description={m.savings_accounts_overview_cash_desc()}
        />
        <CardContent className="px-5 pt-3 pb-5">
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
        </CardContent>
      </Card>
      <Card>
        <OverviewHeading icon={LockClosedIcon} title={m.savings_accounts_overview_closing()} />
        <CardContent className="px-5 pt-3 pb-5">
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
        </CardContent>
      </Card>
    </div>
  );
}

function OverviewHeading({
  icon: Icon,
  title,
  description,
}: {
  icon: typeof UsersIcon;
  title: string;
  description?: string;
}) {
  return (
    <CardHeader className="flex-row items-center gap-3 px-5 pt-5 pb-3">
      <GlyphTile className="size-10 rounded-lg [&_svg]:size-5">
        <Icon />
      </GlyphTile>
      <div className="min-w-0">
        <CardTitle className="text-md font-semibold tracking-snug">{title}</CardTitle>
        {description && <Tag className="mt-1">{description}</Tag>}
      </div>
    </CardHeader>
  );
}
