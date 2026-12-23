import { listFoundationReport } from "@cendekia/api-client/finance";
import { listMyUnits } from "@cendekia/api-client/org";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Block } from "@cendekia/ui/components/page";
import { Tag } from "@cendekia/ui/components/tag";
import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";

import type { Period } from "~/lib/period";

import { ReportDownload } from "./report-download";
import { CloseBadge, day, money, More, Movements, nextActor, Wait } from "./report-parts";

const accept = {
  pdf: "application/pdf",
  xlsx: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
};

/** Every school of the foundation side by side. A school without figures stays in the list and says so. */
export function FoundationReport({
  period,
  head,
  title,
}: {
  period: Period;
  title: string;
  head: (page: { title: string; actions?: ReactNode }) => ReactNode;
}) {
  const foundation = useQuery({
    queryKey: ["my-foundation"],
    queryFn: async () => {
      const units = await listMyUnits({ limit: 100 });
      if (units.status !== 200) throw new Error();
      const id = units.data.items.find((row) => row.roles.includes("foundation_board"))?.unit
        .foundationId;
      if (!id) throw new Error();
      return id;
    },
  });
  const headers = { "X-Foundation-ID": foundation.data ?? "" };
  const query = useInfiniteQuery({
    queryKey: ["foundation-report", foundation.data, period],
    enabled: !!foundation.data,
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) => {
      const report = await listFoundationReport({ ...period, cursor: pageParam }, { headers });
      if (report.status !== 200 || report.data instanceof Blob) throw new Error();
      return report.data;
    },
    getNextPageParam: (last) => last.nextCursor,
  });
  const report = query.data?.pages[0];
  const rows = query.data?.pages.flatMap((page) => page.items) ?? [];
  return (
    <>
      {head({
        title,
        actions: report && (
          <ReportDownload
            label={title}
            source={{
              direct: async (format) => {
                const response = await listFoundationReport(period, {
                  headers: { ...headers, Accept: accept[format] },
                });
                if (response.status !== 200 || !(response.data instanceof Blob)) throw new Error();
                return response.data;
              },
            }}
          />
        ),
      })}
      {!report ? (
        <Wait query={foundation.isError ? foundation : query} />
      ) : (
        <>
          {report.coverage !== "complete" && (
            <Block>
              <Notice tone="warning" title={m.sr_partial_title()}>
                {report.coverage === "partial" ? m.sr_partial_next() : m.sr_missing()}
              </Notice>
            </Block>
          )}
          {report.totals && <Movements totals={report.totals} />}
          <Block>
            <Card>
              <CardHeader title={m.sr_units()} />
              {rows.length ? (
                <DataList
                  columns={[
                    { label: m.sr_school(), main: true },
                    { label: m.sr_asof(), width: "w-36", hide: "@2xl" },
                    { label: m.sr_cash(), width: "w-32", align: "right", hide: "@xl" },
                    { label: m.sr_closing(), width: "w-32", align: "right", strong: true },
                  ]}
                  rows={rows.map((row) => ({
                    key: row.unitId,
                    cells: [
                      <span key="name" className="min-w-0">
                        <span className="block truncate">{row.unitName}</span>
                        <span className="mt-1 flex flex-wrap items-center gap-1">
                          <CloseBadge status={row.closeStatus} />
                          {nextActor(row) && <Tag>{nextActor(row)}</Tag>}
                        </span>
                      </span>,
                      day(row.lockedThrough),
                      <Difference key="difference" amount={row.physicalDifference} />,
                      money(row.totals?.closingBalance),
                    ],
                  }))}
                />
              ) : (
                <EmptyState className="py-8" title={m.sr_empty()} />
              )}
              <More query={query} />
            </Card>
          </Block>
        </>
      )}
    </>
  );
}

function Difference({ amount }: { amount?: number }) {
  return amount ? (
    <span className="font-medium text-warning-ink">{money(amount)}</span>
  ) : (
    money(amount)
  );
}
