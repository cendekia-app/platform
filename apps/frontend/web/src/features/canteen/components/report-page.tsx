import type { PocketMonth } from "@cendekia/api-client/canteen";
import { formatIsoDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { BankIcon, HandCoinsIcon, StorefrontIcon, WalletIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { MonthSwitch } from "~/components/page/month-switch";
import { PickUnit } from "~/components/states/pick-unit";
import { pocketKinds } from "~/lib/pocket-money";

import { canteenApi, keys } from "../hooks/canteen-api";

/** What happened to pocket money in a month. It names no pupil (0070 FR-016). */
export function ReportPage({ unit }: { unit: string | null }) {
  return unit ? <Report key={unit} unit={unit} /> : <PickUnit title={m.nav_pocket_report()} />;
}

function Report({ unit }: { unit: string }) {
  const [last] = useState(() => formatIsoDate(new Date()).slice(0, 7));
  const [month, go] = useState(last);
  const query = useQuery({
    queryKey: keys.month(unit, month),
    queryFn: () => canteenApi.month(unit, month),
  });
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_pocket_report()} />
      <Block className="max-w-sm">
        <MonthSwitch month={month} first="2026-01" last={last} onGo={go} />
      </Block>
      {query.data ? (
        <Month month={query.data} />
      ) : (
        <Block>
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => null}
            </ListState>
          </Card>
        </Block>
      )}
    </Page>
  );
}

const columns: DataColumn[] = [
  { label: m.cnt_stall(), main: true },
  { label: m.cnt_month_opening(), width: "w-32", align: "right", hide: "@3xl" },
  { label: m.cnt_month_sold(), width: "w-32", align: "right", hide: "@xl" },
  { label: m.cnt_month_paid(), width: "w-32", align: "right", hide: "@xl" },
  { label: m.cnt_month_closing(), width: "w-32", align: "right", strong: true },
];

function Month({ month }: { month: PocketMonth }) {
  const { opening, kinds, closing, lateSales, stalls, cash, bank } = month;
  return (
    <>
      <Block>
        <FigureStrip
          items={[
            { label: m.cnt_month_opening(), value: formatRupiah(opening), icon: <WalletIcon /> },
            { label: m.cnt_month_closing(), value: formatRupiah(closing), icon: <WalletIcon /> },
            { label: m.cnt_all_cash(), value: formatRupiah(cash), icon: <HandCoinsIcon /> },
            { label: m.cnt_bank(), value: formatRupiah(bank), icon: <BankIcon /> },
          ]}
        />
      </Block>
      <Block className="grid items-start gap-3 lg:grid-cols-[2fr_3fr]">
        <Card>
          <CardHeader icon={<WalletIcon />} title={m.cnt_month_changes()} />
          <CardBody>
            <Facts
              items={[
                { label: m.cnt_month_opening(), value: formatRupiah(opening) },
                ...kinds.map(({ kind, count, amount }) => ({
                  label: m.cnt_month_kind({
                    kind: kind === "corrected" ? m.cnt_month_corrected() : pocketKinds[kind](),
                    count: formatNumber(count),
                  }),
                  value: (amount > 0 ? "+" : "") + formatRupiah(amount),
                })),
                { label: m.cnt_month_closing(), value: formatRupiah(closing), strong: true },
              ]}
            />
            {lateSales > 0 && (
              <p className="mt-3 text-sm text-muted-foreground">
                {m.cnt_month_late({ count: formatNumber(lateSales) })}
              </p>
            )}
          </CardBody>
        </Card>
        <Card>
          <CardHeader
            icon={<StorefrontIcon />}
            title={m.nav_stalls()}
            description={m.cnt_month_stalls_about()}
          />
          <DataList
            columns={columns}
            empty={m.cnt_month_stalls_none()}
            rows={stalls.map((stall) => ({
              key: stall.name,
              cells: [
                stall.name,
                formatRupiah(stall.opening),
                formatRupiah(stall.sold - stall.refunded),
                formatRupiah(stall.paid - stall.corrected),
                formatRupiah(stall.closing),
              ],
            }))}
          />
        </Card>
      </Block>
    </>
  );
}
