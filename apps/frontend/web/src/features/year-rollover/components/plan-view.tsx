import type { RolloverClass, YearRollover } from "@cendekia/api-client/roster";
import { formatDate, formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button, buttonVariants } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ChalkboardIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { rolloverApi } from "../hooks/rollover-api";
import type { Access } from "../model/access";
import { blocked } from "../model/checks";
import { classResult, classTarget, totals } from "../model/plan";
import { CheckRows } from "./check-rows";
import { ClassSheet } from "./class-sheet";
import { OpenSheet } from "./open-sheet";

export function PlanView({ unit, id, can }: { unit: string; id: string; can: Access }) {
  const query = useQuery({
    queryKey: ["rollover", unit, "plan", id],
    queryFn: () => rolloverApi.plan(unit, id),
    gcTime: 0,
  });
  if (query.data) return <Plan unit={unit} plan={query.data} can={can} />;
  return (
    <Page>
      <PageHeader title={m.nav_promotion()} />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {() => null}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

/** What this person can do with the plan as it stands; at most one thing leads. */
function usePlanActions(unit: string, plan: YearRollover, can: Access) {
  const cache = useQueryClient();
  const saved = (next: YearRollover) => {
    cache.setQueryData(["rollover", unit, "plan", plan.id], next);
    void cache.invalidateQueries({ queryKey: ["rollover", unit, "students", plan.id] });
  };
  const again = () =>
    void cache.invalidateQueries({ queryKey: ["rollover", unit, "plan", plan.id] });
  const submit = useCommand<void, YearRollover>({
    send: () => rolloverApi.submit(unit, plan),
    done: (next) => {
      saved(next);
      toast.success(m.roll_submitted());
    },
  });
  const waiting = plan.status === "submitted";
  return {
    saved,
    again,
    submit,
    maySubmit: can.update && (plan.status === "draft" || plan.stale),
    mayReturn: can.giveBack && waiting,
    mayOpen: can.open && waiting && !plan.stale && plan.secondPerson,
  };
}

function Plan({ unit, plan, can }: { unit: string; plan: YearRollover; can: Access }) {
  const { saved, again, submit, maySubmit, mayReturn, mayOpen } = usePlanActions(unit, plan, can);
  const [viewing, view] = useState<RolloverClass>();
  const [asking, ask] = useState<"open" | "return">();
  const [now] = useState(() => Date.now());
  const early = !!plan.opensAt && Date.parse(plan.opensAt) > now;
  const actions = (maySubmit || mayReturn || mayOpen) && (
    <PlanActions
      plan={plan}
      early={early}
      submit={submit}
      maySubmit={maySubmit}
      mayReturn={mayReturn}
      mayOpen={mayOpen}
      onAsk={ask}
    />
  );
  return (
    <Page>
      <PageHeader
        title={m.nav_promotion()}
        meta={[`${plan.sourceYearName} → ${plan.targetYearName}`]}
        actions={actions && <span className="contents max-sm:hidden">{actions}</span>}
      />
      <Remark plan={plan} can={can} failure={submit.failure} />
      <Block className="grid items-start gap-3 @4xl:grid-cols-3">
        <Card className="@4xl:order-last">
          <State plan={plan} />
          <CheckRows
            checks={plan.checks}
            done={plan.status === "locked"}
            classes={can.classes ? plan.targetYearId : undefined}
          />
        </Card>
        <Card className="@4xl:col-span-2">
          <CardHeader
            icon={false}
            title={m.roll_classes()}
            actions={
              can.classes &&
              plan.status !== "locked" && (
                <Link
                  to="/institution/structure"
                  search={(previous) => ({ ...previous, tahun: plan.targetYearId })}
                  className={buttonVariants({ variant: "ghost" })}
                >
                  <ChalkboardIcon aria-hidden />
                  {m.roll_edit_classes({ year: plan.targetYearName })}
                </Link>
              )
            }
          />
          <DataList
            columns={columns}
            rows={plan.classes.map((row) => ({
              key: row.classGroupId ?? "none",
              cells: cells(row),
              onClick: () => view(row),
            }))}
            empty={m.roll_empty()}
          />
        </Card>
      </Block>
      {actions && <ActionDock>{actions}</ActionDock>}
      {viewing && (
        <ClassSheet
          unit={unit}
          plan={plan}
          row={plan.classes.find((row) => row.classGroupId === viewing.classGroupId) ?? viewing}
          editable={can.update && plan.status !== "locked"}
          onSaved={saved}
          onClose={() => view(undefined)}
        />
      )}
      {asking === "open" && (
        <OpenSheet
          unit={unit}
          plan={plan}
          onOpened={(next) => {
            ask(undefined);
            saved(next);
            toast.success(m.roll_open_done({ year: next.targetYearName }));
          }}
          onClose={() => {
            ask(undefined);
            again();
          }}
        />
      )}
      {asking === "return" && (
        <ReturnDialog
          unit={unit}
          plan={plan}
          onReturned={(next) => {
            ask(undefined);
            saved(next);
            toast.success(m.roll_returned());
          }}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}

function PlanActions({
  plan,
  early,
  submit,
  maySubmit,
  mayReturn,
  mayOpen,
  onAsk,
}: Pick<ReturnType<typeof usePlanActions>, "submit" | "maySubmit" | "mayReturn" | "mayOpen"> & {
  plan: YearRollover;
  /** The new year has not begun yet, so it cannot be opened. */
  early: boolean;
  onAsk: (step: "open" | "return") => void;
}) {
  return (
    <>
      {mayReturn && <Button onClick={() => onAsk("return")}>{m.roll_return()}</Button>}
      {maySubmit && (
        <Button
          variant="primary"
          disabled={blocked(plan.checks)}
          loading={submit.busy}
          onClick={() => submit.run()}
        >
          {m.roll_submit()}
        </Button>
      )}
      {mayOpen && (
        <Button
          variant="primary"
          disabled={early || blocked(plan.checks)}
          onClick={() => onAsk("open")}
        >
          {m.roll_open_action()}
        </Button>
      )}
    </>
  );
}

/** The one sentence that explains why the next step is not the usual one. */
function Remark({
  plan,
  can,
  failure,
}: {
  plan: YearRollover;
  can: Access;
  failure: string | undefined;
}) {
  if (failure) return <Notice tone="danger" title={failure} />;
  if (plan.status !== "submitted") return null;
  if (plan.stale)
    return <Notice tone="warning" title={can.update ? m.roll_stale() : m.roll_stale_principal()} />;
  if (can.open && !plan.secondPerson) return <Notice tone="warning" title={m.roll_same_person()} />;
  return null;
}

const states: Record<YearRollover["status"] | "stale", { label: () => string; tone: BadgeTone }> = {
  draft: { label: m.roll_state_draft, tone: "neutral" },
  submitted: { label: m.roll_state_submitted, tone: "warning" },
  stale: { label: m.roll_state_stale, tone: "warning" },
  locked: { label: m.roll_state_locked, tone: "success" },
};

function State({ plan }: { plan: YearRollover }) {
  const state = states[plan.stale ? "stale" : plan.status];
  const sum = totals(plan.classes);
  return (
    <Facts
      className="border-b px-5 pt-2 pb-1"
      items={[
        { label: m.roll_status(), value: <Badge tone={state.tone}>{state.label()}</Badge> },
        { label: m.roll_first_day(), value: formatDate(new Date(plan.startsOn)) },
        ...(plan.lockedAt
          ? [{ label: m.roll_opened(), value: formatDateTime(new Date(plan.lockedAt)) }]
          : plan.opensAt
            ? [{ label: m.roll_opens(), value: formatDateTime(new Date(plan.opensAt)) }]
            : []),
        { label: m.roll_promoted(), value: formatNumber(sum.promoted) },
        { label: m.roll_repeated(), value: formatNumber(sum.repeated) },
        { label: m.roll_graduated(), value: formatNumber(sum.graduated) },
      ]}
    />
  );
}

const columns: DataColumn[] = [
  { label: m.roll_class(), main: true },
  { label: m.roll_pupils(), width: "w-16", hide: "@lg" },
  { label: m.roll_result(), width: "w-44", hide: "@lg" },
  { label: m.roll_target(), width: "w-32", strong: true },
];

const cells = (row: RolloverClass): ReactNode[] => [
  <span key="name" className="truncate">
    {row.name || m.roll_no_class()}
  </span>,
  formatNumber(row.pupils),
  classResult(row),
  row.undecided ? (
    <Badge key="target" tone="warning">
      {m.roll_count_undecided({ n: row.undecided })}
    </Badge>
  ) : (
    <span key="target" className="truncate">
      {classTarget(row)}
    </span>
  ),
];

function ReturnDialog({
  unit,
  plan,
  onReturned,
  onClose,
}: {
  unit: string;
  plan: YearRollover;
  onReturned: (plan: YearRollover) => void;
  onClose: () => void;
}) {
  const command = useCommand<void, YearRollover>({
    send: () => rolloverApi.giveBack(unit, plan),
    done: onReturned,
  });
  return (
    <AlertDialog open onOpenChange={(open) => !open && !command.busy && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.roll_return_ask()}</AlertDialogTitle>
          <AlertDialogDescription>{m.roll_return_about()}</AlertDialogDescription>
          <Failure text={command.failure} />
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button disabled={command.busy}>{m.period_cancel()}</Button>
          </AlertDialogCancel>
          <Button variant="primary" loading={command.busy} onClick={() => command.run()}>
            {m.roll_return()}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
