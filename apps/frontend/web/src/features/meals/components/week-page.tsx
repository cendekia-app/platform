import type { MealService, MealWeek } from "@cendekia/api-client/meals";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { cn } from "@cendekia/ui/lib/utils";
import {
  ArrowClockwiseIcon,
  CaretLeftIcon,
  CaretRightIcon,
  ForkKnifeIcon,
  PlusIcon,
} from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { shortDay } from "~/lib/day-text";
import { addDays, daySpan, mondayOf } from "~/lib/week";

import { meals } from "../api/services";
import { type Rights, runningOrder } from "../model/portions";
import { slotText, sourceText } from "./fields";
import { MenuPlan } from "./menu-plan";
import { ServiceDesk, Status } from "./service-desk";

type Props = { unit: string; account?: string; can: Rights };
type Plan = { service?: MealService; copy?: boolean };

const emptyIcon = <ForkKnifeIcon />;
function Dates({ data, day, move }: { data: MealWeek; day: string; move: (date: string) => void }) {
  const days = Array.from({ length: 7 }, (_, i) => addDays(data.start, i));
  const dates = new Set(data.items.map((s) => s.plan.day));
  return (
    <section aria-label={m.mls_days()} className="space-y-3">
      <div className="flex flex-wrap items-center gap-2">
        <Button aria-label={m.mls_previous()} onClick={() => move(addDays(day, -7))}>
          <CaretLeftIcon />
        </Button>
        <strong className="text-sm tabular-nums">
          {daySpan(data.start, addDays(data.start, 6))}
        </strong>
        <Button aria-label={m.mls_next()} onClick={() => move(addDays(day, 7))}>
          <CaretRightIcon />
        </Button>
        {day !== data.today && <Button onClick={() => move(data.today)}>{m.mls_today()}</Button>}
      </div>
      <div className="grid grid-cols-4 gap-1 sm:grid-cols-7">
        {days.map((d) => (
          <button
            key={d}
            type="button"
            aria-pressed={d === day}
            aria-label={shortDay(d)}
            onClick={() => move(d)}
            className={cn(
              "flex min-h-14 flex-col items-center justify-center gap-0.5 rounded-lg px-1 py-1.5 text-sm tabular-nums outline-none focus-visible:ring-2 focus-visible:ring-ring",
              d === day ? "bg-primary-soft font-semibold text-primary-ink" : "hover:bg-subtle",
            )}
          >
            <span>{shortDay(d).split(",")[0]}</span>
            <span>{formatNumber(Number(d.slice(-2)))}</span>
            <span className={cn("size-1 rounded-full", dates.has(d) && "bg-current")} />
          </button>
        ))}
      </div>
    </section>
  );
}
function Week({ unit, can, account }: Props) {
  const [chosen, pick] = useState<string>();
  const [id, open] = useState<string>();
  const [plan, show] = useState<Plan>();
  const start = chosen ? mondayOf(chosen) : undefined;
  const query = useQuery({
    queryKey: ["meals", unit, account, start],
    queryFn: () => meals(unit).week(start),
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  const refresh = () => void query.refetch();
  const move = (date: string) => {
    pick(date);
    open(undefined);
  };
  return (
    <ListState query={query} explain={errorMessage}>
      {(data) => {
        const day = chosen ?? data.today;
        const service = data.items.find((s) => s.id === id);
        const order = runningOrder(data.items, day);
        const create = can.create && day >= data.today && (
          <Button variant="primary" onClick={() => show({})}>
            <PlusIcon />
            {m.mls_create()}
          </Button>
        );
        const reload = (
          <Button onClick={refresh}>
            <ArrowClockwiseIcon />
            {m.mls_refresh()}
          </Button>
        );
        return (
          <>
            {service ? (
              <ServiceDesk
                key={service.id + service.version}
                {...{ unit, service, can, data, refresh }}
                back={() => open(undefined)}
                edit={(copy) => show({ service, copy })}
              />
            ) : (
              <Page>
                <PageHeader
                  title={m.mls_title()}
                  actions={
                    <>
                      {reload}
                      <div className="hidden sm:contents">{create}</div>
                    </>
                  }
                />
                <Block>
                  <Card>
                    <CardBody>
                      <Dates {...{ data, day, move }} />
                      {order.length ? (
                        <ul className="mt-4 divide-y border-t">
                          {order.map((s) => (
                            <li
                              key={s.id}
                              className="flex flex-wrap items-center justify-between gap-3 py-4 text-sm"
                            >
                              <div className="min-w-0 space-y-1 wrap-anywhere">
                                <div className="flex flex-wrap items-center gap-2">
                                  <strong className="text-base">{slotText[s.plan.slot]()}</strong>
                                  <Status service={s} />
                                </div>
                                <p className="text-muted-foreground">{sourceText(s.plan)}</p>
                                <p>{s.plan.menu}</p>
                              </div>
                              <Button onClick={() => open(s.id)}>
                                {m.mls_open()}
                                <CaretRightIcon />
                              </Button>
                            </li>
                          ))}
                        </ul>
                      ) : (
                        <EmptyState
                          title={m.mls_empty()}
                          description={create ? m.mls_empty_hint() : undefined}
                          icon={emptyIcon}
                        />
                      )}
                    </CardBody>
                  </Card>
                </Block>
                {create && <ActionDock>{create}</ActionDock>}
              </Page>
            )}
            {plan && (
              <MenuPlan
                {...plan}
                unit={unit}
                today={data.today}
                initial={plan.copy ? addDays(day < data.today ? data.today : day, 1) : day}
                close={() => show(undefined)}
                done={(out, date) => {
                  toast.success(m.mls_saved());
                  show(undefined);
                  open(out.id);
                  pick(date);
                  if (start === mondayOf(date)) refresh();
                }}
              />
            )}
          </>
        );
      }}
    </ListState>
  );
}

export function MealsPage({ unit, ...props }: Omit<Props, "unit"> & { unit: string | null }) {
  return unit ? (
    <Week key={unit + props.account} unit={unit} {...props} />
  ) : (
    <PickUnit title={m.mls_title()} />
  );
}
