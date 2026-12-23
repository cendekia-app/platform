import {
  getWeeklyReport,
  listWeeklyReports,
  type StaffSignals,
  type WeeklyReport,
} from "@cendekia/api-client/finance";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CaretRightIcon } from "@phosphor-icons/react";
import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { useActiveUnit } from "~/hooks";

import { byNotes, noted, signalsOf } from "../model/staff-signals";
import { ReportDownload } from "./report-download";
import { day, money, Wait } from "./report-parts";

/** The choice at the end of the week list that loads earlier weeks. */
const older = "older";
const weekLabel = (week: { weekStart: string; weekEnd: string }) =>
  `${day(week.weekStart)} – ${day(week.weekEnd)}`;

export function LiveWeekly() {
  const [unit] = useActiveUnit();
  const [selected, setSelected] = useState<string>();
  const list = useInfiniteQuery({
    queryKey: ["weeks", unit],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) => {
      const result = await listWeeklyReports({ cursor: pageParam });
      if (result.status !== 200) throw new Error();
      return result.data;
    },
    getNextPageParam: (last) => last.nextCursor,
  });
  const weeks = list.data?.pages.flatMap((page) => page.items) ?? [];
  const id = weeks.find((week) => week.id === selected)?.id ?? weeks[0]?.id;
  const week = useQuery({
    queryKey: ["week", unit, id],
    enabled: !!id,
    queryFn: async () => {
      const result = await getWeeklyReport(id ?? "");
      if (result.status !== 200 || result.data instanceof Blob) throw new Error();
      return result.data;
    },
  });
  return (
    <Page>
      <PageHeader
        title={m.sr_weekly()}
        actions={
          id && (
            <>
              <Select
                aria-label={m.sr_week()}
                className="min-w-72 max-sm:min-w-0"
                value={id}
                onValueChange={(value) =>
                  value === older ? void list.fetchNextPage() : setSelected(value)
                }
                options={[
                  ...weeks.map((item) => ({ value: item.id, label: weekLabel(item) })),
                  ...(list.hasNextPage ? [{ value: older, label: m.sr_older_weeks() }] : []),
                ]}
              />
              {week.data && (
                <ReportDownload
                  key={id}
                  pdfOnly
                  label={`${m.sr_weekly()} ${day(week.data.weekStart)}`}
                  source={{
                    direct: async () => {
                      const result = await getWeeklyReport(id, {
                        headers: { Accept: "application/pdf" },
                      });
                      if (result.status !== 200 || !(result.data instanceof Blob))
                        throw new Error();
                      return result.data;
                    },
                  }}
                />
              )}
            </>
          )
        }
      />
      {!list.data ? (
        <Wait query={list} />
      ) : !id ? (
        <Block>
          <Card>
            <EmptyState
              className="py-10"
              title={m.sr_weekly_none()}
              description={m.sr_weekly_none_next()}
            />
          </Card>
        </Block>
      ) : week.data ? (
        <Staff key={id} week={week.data} />
      ) : (
        <Wait query={week} />
      )}
    </Page>
  );
}

function Staff({ week }: { week: WeeklyReport }) {
  const [open, setOpen] = useState<StaffSignals>();
  return (
    <Block>
      <Card>
        <CardHeader title={m.weekly_report_notes_title()} description={m.sr_weekly_desc()} />
        {week.staff.length ? (
          <ul className="divide-y pb-1.5">
            {byNotes(week.staff).map((staff) => {
              const notes = noted(staff);
              return (
                <li key={staff.staffId}>
                  <button
                    type="button"
                    onClick={() => setOpen(staff)}
                    className="flex min-h-14 w-full items-center gap-3 px-5 py-3 text-left text-sm transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus"
                  >
                    <Avatar aria-hidden size="md" name={staff.staffName} />
                    <span className="flex min-w-0 flex-1 flex-col gap-1.5 @2xl:flex-row @2xl:items-center @2xl:gap-4">
                      <span className="truncate font-medium @2xl:w-56 @2xl:shrink-0">
                        {staff.staffName}
                      </span>
                      <span className="flex flex-wrap gap-1">
                        {notes.length ? (
                          notes.map((note) => (
                            <Badge key={note.key} tone="warning">
                              {note.label} {formatNumber(note.count ?? 0)}
                            </Badge>
                          ))
                        ) : (
                          <span className="text-muted-foreground">{m.sr_no_notes()}</span>
                        )}
                      </span>
                    </span>
                    <CaretRightIcon aria-hidden className="size-4 shrink-0 text-faint-foreground" />
                  </button>
                </li>
              );
            })}
          </ul>
        ) : (
          <EmptyState className="py-8" title={m.sr_empty()} />
        )}
      </Card>
      {open && <Signals staff={open} week={week} onClose={() => setOpen(undefined)} />}
    </Block>
  );
}

function Signals({
  staff,
  week,
  onClose,
}: {
  staff: StaffSignals;
  week: WeeklyReport;
  onClose: () => void;
}) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{staff.staffName}</SheetTitle>
          <SheetDescription>{weekLabel(week)}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <dl className="divide-y text-sm">
            {signalsOf(staff).map((signal) => (
              <div key={signal.key} className="flex items-start justify-between gap-4 py-3">
                <dt className="min-w-0">
                  <span className="block font-medium">{signal.label}</span>
                  <span className="block text-muted-foreground">{signal.hint}</span>
                </dt>
                <dd className="shrink-0 text-right tabular">
                  <span className="block font-semibold">
                    {signal.count === undefined ? "—" : formatNumber(signal.count)}
                  </span>
                  {!!signal.amount && (
                    <span className="block text-muted-foreground">{money(signal.amount)}</span>
                  )}
                </dd>
              </div>
            ))}
          </dl>
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}
