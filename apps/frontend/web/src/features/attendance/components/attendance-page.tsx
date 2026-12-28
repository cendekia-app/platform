import type { Classes } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { CalendarDaysIcon } from "@heroicons/react/24/outline";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { LeaveGuard } from "~/components/flow/leave-guard";
import { PageMessage } from "~/components/states/page-message";

import { classDay } from "../hooks/attendance-api";
import { useHeldView, type views } from "../hooks/use-held-view";
import { ClassList } from "./class-list";
import { MonthPanel } from "./month-panel";
import { RegisterPanel } from "./register-panel";

type Can = { submit: boolean; correct: boolean; month: boolean; policies: boolean };
type View = (typeof views)[number];

/**
 * Daily attendance. A homeroom teacher lands on their class; a principal on every class of the day, with the monthly
 * recap beside it. The day and the open class live in the URL, so back, reload and a shared link all work.
 */
export function AttendancePage({ unit: scopeUnit, can }: { unit: string | null; can: Can }) {
  const page = useHeldView(scopeUnit);
  const { unit, tanggal, kelas: open, tampilan: view } = page.shown;
  const asked = tanggal?.toISOString().slice(0, 10);
  const query = useQuery({
    queryKey: ["attendance-classes", unit, asked],
    queryFn: () => classDay(unit ?? "", asked),
    enabled: !!unit,
    refetchOnWindowFocus: false,
  });
  const monthly = can.month && view === "bulanan";
  return (
    <Page>
      <LeaveGuard active={page.held} moved={page.moved} onStay={page.stay} onLeave={page.leave} />
      <PageHeader
        title={m.presence_title()}
        actions={
          !!unit &&
          !monthly && (
            <DatePicker
              label={m.presence_day()}
              value={asked ?? query.data?.today ?? ""}
              max={query.data?.today}
              onChange={(next) => page.go({ tanggal: next ? new Date(`${next}T00:00:00Z`) : null })}
            />
          )
        }
      />
      <Block className="grid gap-3">
        {!unit ? (
          <PageMessage>{m.pupil_choose()}</PageMessage>
        ) : (
          <>
            {can.month && (
              <Segmented<View>
                label={m.presence_view()}
                value={view}
                onChange={(next) => page.go({ tampilan: next })}
                options={[
                  { value: "harian", label: m.presence_daily() },
                  { value: "bulanan", label: m.presence_monthly() },
                ]}
                className="sm:justify-self-start"
              />
            )}
            {query.data ? (
              monthly ? (
                <MonthPanel
                  unit={unit}
                  classes={query.data.items}
                  today={query.data.today}
                  open={open}
                  onOpen={(id) => page.go({ kelas: id })}
                />
              ) : (
                <Daily
                  unit={unit}
                  data={query.data}
                  day={asked ?? query.data.today}
                  can={can}
                  open={open}
                  onOpen={(id) => page.go({ kelas: id })}
                  onDirty={page.hold}
                />
              )
            ) : (
              <Card>
                <ListState query={query} explain={errorMessage}>
                  {() => null}
                </ListState>
              </Card>
            )}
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
  return <ClassList data={data} day={day} overview={can.month} onOpen={onOpen} />;
}
