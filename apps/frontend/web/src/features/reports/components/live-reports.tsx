import {
  getStudentStatement,
  listAccountStatement,
  listClassGroupReport,
  listDormantAccounts,
  listUnitReport,
} from "@cendekia/api-client/finance";
import { formatIsoDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, NameCell } from "@cendekia/ui/components/data-list";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { ArrowLeftIcon } from "@phosphor-icons/react";
import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import { useActiveUnit, useClassScope } from "~/hooks";
import { presetPeriod, validPeriod, type Period, type PeriodPreset } from "~/lib/period";

import { FoundationReport } from "./foundation-report";
import { ReportDownload } from "./report-download";
import { day, More, Movements, Wait } from "./report-parts";

/** `head` draws the page's header, so each level names itself and offers its own download. */
type Head = (page: { title: string; actions?: ReactNode; back?: () => void }) => ReactNode;
type Params = { period: Period; unit: string; canExport: boolean; head: Head };
type Target = { id: string; name: string };
const first = undefined as string | undefined;

function Statement({ account, back, ...props }: Params & { account: Target; back: () => void }) {
  const { period, unit, canExport, head } = props;
  const summary = useQuery({
    queryKey: ["statement", unit, period, account.id],
    queryFn: async () => {
      const result = await getStudentStatement(account.id, period);
      if (result.status !== 200) throw new Error();
      return result.data;
    },
  });
  const lines = useInfiniteQuery({
    queryKey: ["statement-lines", unit, period, account.id],
    initialPageParam: first,
    queryFn: async ({ pageParam }) => {
      const result = await listAccountStatement(account.id, { ...period, cursor: pageParam });
      if (result.status !== 200) throw new Error();
      return result.data;
    },
    getNextPageParam: (last) => last.nextCursor,
  });
  const kinds = {
    deposit: m.sr_deposit(),
    deposit_correction: m.sr_correction(),
    withdrawal: m.sr_withdrawal(),
    deduction: m.sr_deduction(),
    payout: m.sr_payout(),
    reversal: m.sr_reversal(),
  };
  const items = lines.data?.pages.flatMap((page) => page.items) ?? [];
  return (
    <>
      {head({
        title: account.name,
        back,
        actions: canExport && (
          <ReportDownload
            label={m.sr_file_statement({ name: account.name })}
            source={{ request: { report: "student_statement", accountId: account.id, ...period } }}
          />
        ),
      })}
      {!summary.data || !lines.data ? (
        <Wait query={summary.isError ? summary : lines} />
      ) : (
        <>
          <Movements totals={summary.data.totals} />
          <Block>
            <Card>
              <CardHeader title={m.sr_activity()} />
              {items.length ? (
                <DataList
                  columns={[
                    { label: m.sr_kind(), main: true },
                    { label: m.sr_date(), width: "w-40", hide: "@xl" },
                    { label: m.sr_amount(), width: "w-32", align: "right", strong: true },
                    { label: m.sr_balance(), width: "w-32", align: "right" },
                  ]}
                  rows={items.map((line, index) => ({
                    key: `${line.postingDate}-${String(index)}`,
                    cells: [
                      <span key="kind" className="min-w-0">
                        <span className="block truncate">
                          {line.purposeName ?? kinds[line.kind]}
                        </span>
                        <span className="block text-xs font-normal text-muted-foreground @xl:hidden">
                          {day(line.postingDate)}
                        </span>
                      </span>,
                      day(line.postingDate),
                      formatRupiah(line.amount),
                      formatRupiah(line.balanceAfter),
                    ],
                  }))}
                />
              ) : (
                <EmptyState title={m.sr_empty()} />
              )}
              <More query={lines} />
            </Card>
          </Block>
        </>
      )}
    </>
  );
}

function Summary({
  group,
  title,
  back,
  ...props
}: Params & { group?: string; title: string; back?: () => void }) {
  const { unit, period, canExport, head } = props;
  const [child, setChild] = useState<Target>();
  const query = useInfiniteQuery({
    queryKey: ["savings-summary", unit, group, period],
    initialPageParam: first,
    queryFn: async ({ pageParam }) => {
      const result = group
        ? await listClassGroupReport(group, { ...period, cursor: pageParam })
        : await listUnitReport({ ...period, cursor: pageParam });
      if (result.status !== 200) throw new Error();
      return result.data;
    },
    getNextPageParam: (last) => last.nextCursor,
  });
  if (child) {
    const close = () => setChild(undefined);
    return group ? (
      <Statement {...props} account={child} back={close} />
    ) : (
      <Summary {...props} group={child.id} title={child.name} back={close} />
    );
  }
  const totals = query.data?.pages[0]?.totals;
  const rows = query.data?.pages.flatMap((page) => [...page.items]) ?? [];
  return (
    <>
      {head({
        title,
        back,
        actions: canExport && (
          <ReportDownload
            label={m.sr_file_summary({ name: title })}
            source={{
              request: group
                ? { report: "class_group", classGroupId: group, ...period }
                : { report: "unit", ...period },
            }}
          />
        ),
      })}
      {!totals ? (
        <Wait query={query} />
      ) : (
        <>
          <Movements totals={totals} />
          <Block>
            <Card>
              <CardHeader title={group ? m.sr_students() : m.sr_classes()} />
              {rows.length ? (
                <DataList
                  columns={[
                    { label: group ? m.sr_student() : m.sr_group_name(), main: true },
                    { label: m.sr_opening(), width: "w-32", align: "right", hide: "@3xl" },
                    { label: m.sr_deposit(), width: "w-32", align: "right", hide: "@xl" },
                    { label: m.sr_out(), width: "w-32", align: "right", hide: "@xl" },
                    { label: m.sr_correction(), width: "w-28", align: "right", hide: "@3xl" },
                    { label: m.sr_closing(), width: "w-32", align: "right", strong: true },
                  ]}
                  rows={rows.map((row) => {
                    const student = "accountId" in row;
                    const target = student
                      ? { id: row.accountId, name: row.studentName }
                      : { id: row.classGroupId, name: row.classGroupName };
                    const t = row.totals;
                    return {
                      key: target.id,
                      onClick:
                        target.id === "00000000-0000-0000-0000-000000000000"
                          ? undefined
                          : () => setChild(target),
                      cells: [
                        student ? (
                          <NameCell key="name" name={target.name} size="sm" />
                        ) : (
                          <span key="name" className="truncate">
                            {target.name}
                          </span>
                        ),
                        formatRupiah(t.openingBalance),
                        formatRupiah(t.depositAmount),
                        formatRupiah(
                          t.deductionAmount + t.withdrawalAmount + (t.payoutAmount ?? 0),
                        ),
                        formatRupiah(t.correctionNetAmount),
                        formatRupiah(t.closingBalance),
                      ],
                    };
                  })}
                />
              ) : (
                <EmptyState title={m.sr_empty()} />
              )}
              <More query={query} />
            </Card>
          </Block>
        </>
      )}
    </>
  );
}

function Dormant({ unit, canExport, head, title }: Omit<Params, "period"> & { title: string }) {
  const query = useInfiniteQuery({
    queryKey: ["dormant", unit],
    initialPageParam: first,
    queryFn: async ({ pageParam }) => {
      const result = await listDormantAccounts({ cursor: pageParam });
      if (result.status !== 200) throw new Error();
      return result.data;
    },
    getNextPageParam: (last) => last.nextCursor,
  });
  const items = query.data?.pages.flatMap((page) => page.items) ?? [];
  return (
    <>
      {head({
        title,
        actions: canExport && items.length > 0 && (
          <ReportDownload
            label={m.sr_dormant()}
            source={{ request: { report: "dormant_accounts" } }}
          />
        ),
      })}
      {!query.data ? (
        <Wait query={query} />
      ) : (
        <Block>
          <Card>
            <CardHeader title={m.sr_dormant()} description={m.reconciliation_dormant_desc()} />
            {items.length ? (
              <DataList
                columns={[
                  { label: m.sr_student(), main: true },
                  { label: m.sr_last_movement(), width: "w-40", hide: "@xl" },
                  { label: m.sr_days(), width: "w-40", align: "right", hide: "@md" },
                  { label: m.sr_balance(), width: "w-32", align: "right", strong: true },
                ]}
                rows={items.map((account) => ({
                  key: account.accountId,
                  cells: [
                    <NameCell key="name" name={account.studentName} size="sm" />,
                    account.lastMovementDate ? day(account.lastMovementDate) : m.sr_never(),
                    account.lastMovementDate
                      ? m.sr_day_count({ count: formatNumber(account.inactiveDays) })
                      : "—",
                    formatRupiah(account.balance),
                  ],
                }))}
              />
            ) : (
              <EmptyState title={m.sr_dormant_none()} />
            )}
            <More query={query} />
          </Card>
        </Block>
      )}
    </>
  );
}

type View = "movements" | "dormant";
type Choice = PeriodPreset | "custom";

export function LiveReports({
  canExport,
  recap = false,
  board = false,
}: {
  canExport: boolean;
  recap?: boolean;
  board?: boolean;
}) {
  const [unit] = useActiveUnit();
  const [today] = useState(() => formatIsoDate(new Date()));
  const [choice, setChoice] = useState<Choice>("month");
  const [period, setPeriod] = useState(() => presetPeriod("month", today));
  const [view, setView] = useState<View>("movements");
  const presets: { value: Choice; label: string }[] = [
    { value: "month", label: m.sr_this_month() },
    { value: "last_month", label: m.sr_last_month() },
    { value: "school_year", label: m.sr_school_year() },
    { value: "custom", label: m.sr_pick_dates() },
  ];
  const pick = (value: string) => {
    const next = presets.find((preset) => preset.value === value)?.value;
    if (!next) return;
    setChoice(next);
    if (next !== "custom") setPeriod(presetPeriod(next, today));
  };
  const head: Head = ({ title, actions, back }) => (
    <PageHeader
      title={
        back ? (
          <span className="flex items-center gap-2">
            <Button variant="ghost" size="icon" aria-label={m.sr_back()} onClick={back}>
              <ArrowLeftIcon aria-hidden />
            </Button>
            {title}
          </span>
        ) : (
          title
        )
      }
      actions={actions || undefined}
    >
      <div className="flex flex-wrap items-center gap-2">
        {!recap && !board && !back && (
          <Segmented
            label={m.sr_view()}
            value={view}
            onChange={setView}
            className="max-sm:w-full"
            options={[
              { value: "movements", label: m.sr_activity() },
              { value: "dormant", label: m.sr_dormant() },
            ]}
          />
        )}
        {view === "movements" && (
          <>
            <Select
              aria-label={m.sr_period()}
              className="w-44 max-sm:w-full"
              options={presets}
              value={choice}
              onValueChange={pick}
            />
            {choice === "custom" && (
              <div className="grid gap-2 max-sm:w-full sm:grid-cols-2">
                <DatePicker
                  label={m.sr_from()}
                  today={today}
                  max={period.to}
                  value={period.from}
                  onChange={(from) => setPeriod((current) => ({ ...current, from }))}
                />
                <DatePicker
                  label={m.sr_to()}
                  today={today}
                  min={period.from}
                  max={today}
                  value={period.to}
                  onChange={(to) => setPeriod((current) => ({ ...current, to }))}
                />
              </div>
            )}
          </>
        )}
      </div>
    </PageHeader>
  );
  const props = { unit: unit ?? "", canExport, head };
  const title = recap ? m.sr_group() : board ? m.sr_board() : m.sr_unit();
  return (
    <Page>
      {view === "dormant" ? (
        <Dormant {...props} title={title} />
      ) : validPeriod(period, today) ? (
        <PeriodReport {...props} period={period} board={board} recap={recap} title={title} />
      ) : (
        <>
          {head({ title })}
          <Block>
            <Card pad>
              <p role="alert" className="text-sm text-destructive-ink">
                {m.sr_invalid()}
              </p>
            </Card>
          </Block>
        </>
      )}
    </Page>
  );
}

function PeriodReport({
  board,
  recap,
  title,
  ...props
}: Params & { board: boolean; recap: boolean; title: string }) {
  const scope = useClassScope();
  const group = scope.resolvedClassGroupId ?? scope.classGroupId ?? undefined;
  const { period, unit, head } = props;
  const key = unit + period.from + period.to;
  if (board) return <FoundationReport key={key} period={period} head={head} title={title} />;
  if (recap && !group)
    return (
      <>
        {head({ title })}
        <Block>
          <Card>
            <EmptyState title={m.sr_class()} />
          </Card>
        </Block>
      </>
    );
  return (
    <Summary
      key={key + group}
      {...props}
      group={recap ? group : undefined}
      title={recap ? (scope.className ?? title) : title}
    />
  );
}
