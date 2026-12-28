import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Link } from "@tanstack/react-router";
import { parseAsStringLiteral, useQueryState } from "nuqs";
import { useState } from "react";

import { ExportMenu } from "~/components/data-transfer/export-menu";

import { bookTable } from "../model/grant";
import { CashBookDialogs, type BookStep } from "./cash-book-dialogs";
import { LimitsCard } from "./limits-card";
import { RecordsCard } from "./records-card";
import { ReportsCard } from "./reports-card";
import { SpendingCard } from "./spending-card";
import { WithGrant, type OneGrant } from "./with-grant";

/** What came in from a grant and what it was spent on (spec 0056, FR-030 to FR-036). */
export function CashBookPage({
  unit,
  canPlan,
  canRecord,
}: {
  unit: string | null;
  canPlan: boolean;
  canRecord: boolean;
}) {
  return (
    <WithGrant unit={unit} title={m.nav_bos_cash_book()} canPlan={canPlan}>
      {(one) => <CashBook key={one.grant.id} {...one} canRecord={canRecord} />}
    </WithGrant>
  );
}

const views = ["kebutuhan", "catatan"] as const;

function CashBook({ unit, grant, picker, settle, canRecord }: OneGrant & { canRecord: boolean }) {
  const [view, show] = useQueryState("lihat", parseAsStringLiteral(views).withDefault("kebutuhan"));
  const [asking, ask] = useState<BookStep>();
  const { title, year, granted, carried, totals, reports, records, approved } = grant;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_bos_cash_book()}
        actions={
          <>
            {picker}
            {records.length > 0 && (
              <ExportMenu
                subject={m.bos_book_export({ title, year })}
                table={() => bookTable(grant)}
              />
            )}
            {canRecord && (
              <Button variant="primary" onClick={() => ask({ kind: "income" })}>
                {m.bos_income()}
              </Button>
            )}
          </>
        }
      />
      <Block>
        <FigureStrip
          items={[
            {
              label: m.bos_received(),
              value: formatRupiah(totals.received),
              foot: m.bos_received_of({ amount: formatRupiah(granted) }),
            },
            {
              label: m.bos_spent(),
              value: formatRupiah(totals.spent),
              foot: m.bos_spent_of({ amount: formatRupiah(totals.planned) }),
            },
            {
              label: m.bos_left(),
              value: formatRupiah(totals.left),
              foot: carried
                ? m.bos_money_carried({ amount: formatRupiah(carried) })
                : m.bos_money_plain(),
            },
          ]}
        />
      </Block>
      {!approved && (
        <Block>
          <Notice
            tone="warning"
            title={m.bos_wait_approval()}
            action={
              <Button asChild>
                <Link to="/quality/rkas" search={{ dana: grant.id }}>
                  {m.bos_see_plan()}
                </Link>
              </Button>
            }
          />
        </Block>
      )}
      {reports.length > 0 && (
        <Block>
          <ReportsCard
            reports={reports}
            onSent={canRecord ? (report) => ask({ kind: "report", report }) : undefined}
          />
        </Block>
      )}
      <Block className="flex flex-col gap-3">
        <Segmented
          className="max-sm:w-full max-sm:*:flex-1"
          label={m.bos_view()}
          value={view}
          onChange={(next) => void show(next)}
          options={[
            { value: "kebutuhan", label: m.bos_view_items() },
            { value: "catatan", label: m.bos_view_records() },
          ]}
        />
        {view === "kebutuhan" ? (
          <SpendingCard
            grant={grant}
            onSpend={canRecord && approved ? (item) => ask({ kind: "spend", item }) : undefined}
          />
        ) : (
          <RecordsCard grant={grant} onOpen={(record) => ask({ kind: "read", record })} />
        )}
      </Block>
      <Block>
        <LimitsCard grant={grant} measure="spent" />
      </Block>
      {asking && (
        <CashBookDialogs
          {...{ unit, grant, asking, canRecord }}
          onAsk={ask}
          onSaved={(saved, message) => {
            settle(saved, message);
            ask(undefined);
          }}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}
