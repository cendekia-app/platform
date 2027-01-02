import type { Classes } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { CalendarDaysIcon } from "@heroicons/react/24/outline";
import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { LeaveGuard } from "~/components/flow/leave-guard";
import { PageMessage } from "~/components/states/page-message";

import { classDay } from "../hooks/attendance-api";
import { useHeldView, type views } from "../hooks/use-held-view";
import { ClassList } from "./class-list";
import { MonthPanel } from "./month-panel";
import { RegisterPanel } from "./register-panel";
import { ReviewPanel } from "./review-panel";
import type { ReviewCan } from "./review-sheet";
import { SemesterPanel } from "./semester-panel";

type Can = ReviewCan & {
  register: boolean;
  submit: boolean;
  correct: boolean;
  month: boolean;
  policies: boolean;
  semester: boolean;
  review: boolean;
};
type View = (typeof views)[number];

const tabsFor = (can: Can) =>
  [
    { value: "harian" as const, label: m.presence_daily(), shown: can.register },
    { value: "bulanan" as const, label: m.presence_monthly(), shown: can.month },
    { value: "semester" as const, label: m.recap_tab(), shown: can.semester },
    { value: "tinjauan" as const, label: m.review_tab(), shown: can.review },
  ].filter(({ shown }) => shown);

/**
 * Daily attendance. A homeroom teacher lands on their class; a principal on every class of the day. The recaps and
 * what waits for review sit beside it; an operator has the semester recap alone. The day and the open class live in the
 * URL, so back, reload and a shared link all work.
 */
export function AttendancePage({
  unit: scopeUnit,
  can,
  phoneScope,
}: {
  unit: string | null;
  can: Can;
  phoneScope?: ReactNode;
}) {
  const page = useHeldView(scopeUnit);
  const { unit, tanggal, kelas: open, tampilan } = page.shown;
  const tabs = tabsFor(can);
  const view = tabs.some(({ value }) => value === tampilan)
    ? tampilan
    : (tabs[0]?.value ?? "harian");
  const asked = tanggal?.toISOString().slice(0, 10);
  const query = useQuery({
    queryKey: ["attendance-classes", unit, asked],
    queryFn: () => classDay(unit ?? "", asked),
    enabled: !!unit && can.register,
    refetchOnWindowFocus: false,
  });
  return (
    <Page className="max-sm:gap-2 max-sm:[&_[data-slot=page-header]_h1]:w-full max-sm:[&_[data-slot=page-header]_h1+div]:w-full max-sm:[&_[data-slot=page-header]_h1+div>span]:w-full [&_[data-slot=page-header]_span]:min-w-0">
      <LeaveGuard active={page.held} moved={page.moved} onStay={page.stay} onLeave={page.leave} />
      <PageHeader
        title={m.presence_title()}
        meta={
          unit
            ? [
                <div key="scope" className="flex w-full flex-wrap items-center gap-2 sm:contents">
                  {phoneScope}
                  {view === "harian" && (
                    <DatePicker
                      className="h-auto min-h-9 max-w-full max-sm:flex-auto pointer-coarse:h-auto pointer-coarse:min-h-11 pointer-coarse:[&_button]:min-h-11 [&_button>span]:whitespace-normal"
                      label={m.presence_day()}
                      value={asked ?? query.data?.today ?? ""}
                      max={query.data?.today}
                      onChange={(next) =>
                        page.go({ tanggal: next ? new Date(`${next}T00:00:00Z`) : null })
                      }
                    />
                  )}
                </div>,
              ]
            : undefined
        }
      />
      <Block className="grid gap-2 sm:gap-3">
        {!unit ? (
          <PageMessage>{m.pupil_choose()}</PageMessage>
        ) : (
          <>
            {tabs.length > 1 && (
              <Segmented<View>
                label={m.presence_view()}
                value={view}
                onChange={(next) => page.go({ tampilan: next })}
                options={tabs}
                className="sm:justify-self-start"
              />
            )}
            <Panel
              view={view}
              unit={unit}
              can={can}
              open={open}
              asked={asked}
              query={query}
              go={page.go}
              hold={page.hold}
            />
          </>
        )}
      </Block>
    </Page>
  );
}

function Daily({
  unit,
  data,
  day,
  can,
  open,
  onOpen,
  onDirty,
}: {
  unit: string;
  data: Classes;
  day: string;
  can: Can;
  open: string | null;
  onOpen: (id: string | null) => void;
  onDirty: (dirty: boolean) => void;
}) {
  if (data.calendar === "unconfirmed")
    return (
      <Card>
        <EmptyState
          icon={<CalendarDaysIcon />}
          title={m.presence_unconfirmed()}
          description={m.presence_unconfirmed_hint()}
          action={
            can.policies && (
              <Button asChild>
                <Link
                  to="/configuration/policies"
                  search={(kept) => ({ ...kept, unit, topik: "attendance" })}
                >
                  {m.presence_calendar()}
                </Link>
              </Button>
            )
          }
        />
      </Card>
    );
  if (data.calendar === "closed")
    return (
      <PageMessage icon={<CalendarDaysIcon />} description={m.presence_closed_hint()}>
        {m.presence_closed()}
      </PageMessage>
    );
  if (!data.items.length)
    return (
      <PageMessage description={m.presence_no_class_hint()}>{m.presence_no_class()}</PageMessage>
    );
  const only = !can.month && data.items.length === 1;
  const chosen = only ? data.items[0] : data.items.find(({ id }) => id === open);
  if (chosen)
    return (
      <RegisterPanel
        key={`${unit}:${chosen.id}:${day}`}
        unit={unit}
        classGroup={chosen}
        day={day}
        can={can}
        onDirty={onDirty}
        onBack={only ? undefined : () => onOpen(null)}
      />
    );
  return <ClassList data={data} overview={can.month} onOpen={onOpen} />;
}

/** The chosen view. The semester and review views read for themselves; the other two need the classes of the day. */
function Panel({
  view,
  unit,
  can,
  open,
  asked,
  query,
  go,
  hold,
}: {
  view: View;
  unit: string;
  can: Can;
  open: string | null;
  asked: string | undefined;
  query: UseQueryResult<Awaited<ReturnType<typeof classDay>>>;
  go: ReturnType<typeof useHeldView>["go"];
  hold: ReturnType<typeof useHeldView>["hold"];
}) {
  const onOpen = (id: string | null) => go({ kelas: id });
  if (view === "semester") return <SemesterPanel unit={unit} open={open} onOpen={onOpen} />;
  if (view === "tinjauan")
    return <ReviewPanel key={`${unit}:${open}:${asked}`} unit={unit} can={can} onDirty={hold} />;
  if (!query.data)
    return (
      <Card>
        <ListState query={query} explain={errorMessage}>
          {() => null}
        </ListState>
      </Card>
    );
  if (view === "bulanan")
    return (
      <MonthPanel
        unit={unit}
        classes={query.data.items}
        today={query.data.today}
        open={open}
        onOpen={onOpen}
      />
    );
  return (
    <Daily
      unit={unit}
      data={query.data}
      day={asked ?? query.data.today}
      can={can}
      open={open}
      onOpen={onOpen}
      onDirty={hold}
    />
  );
}
