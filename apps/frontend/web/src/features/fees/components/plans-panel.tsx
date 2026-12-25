import type { FeePlan } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import type { DataColumn } from "@cendekia/ui/components/data-list";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { gradeLevels, movePlan, plans, schoolYears } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { dueText, periodsOf, periodText, shortDay } from "../model/periods";
import { kinds, planStates } from "../model/words";
import { FeeList, useListView, useRefresh } from "./fee-list";
import { PlanForm } from "./plan-form";

type View = FeePlan["status"];
const columns: DataColumn[] = [
  { label: m.fee_name(), main: true },
  { label: m.fee_type(), width: "w-32", hide: "@2xl" },
  { label: m.fee_due(), width: "w-44", hide: "@xl" },
  { label: m.fee_amount(), width: "w-28", align: "right", strong: true },
];
const empty: Record<View, () => string> = {
  published: m.fee_plan_none_published,
  draft: m.fee_plan_none_draft,
  archived: m.fee_plan_none_archived,
};

/** What the school charges. The treasurer drafts a fee; the principal puts it in force. */
export function PlansPanel({ unit, can }: { unit: string; can: Access }) {
  const list = useListView<View>(can.publishPlan ? "draft" : "published");
  const refresh = useRefresh(unit);
  const [adding, setAdding] = useState(false);
  const [opened, setOpened] = useState<FeePlan>();
  const [editing, setEditing] = useState<FeePlan>();
  const add = can.createPlan && (
    <Button variant="primary" onClick={() => setAdding(true)}>
      <PlusIcon aria-hidden />
      {m.fee_plan_new()}
    </Button>
  );
  return (
    <>
      <FeeList<FeePlan, View>
        name="plans"
        unit={unit}
        list={list}
        load={(view, cursor) => plans(unit, view, cursor)}
        viewLabel={m.fee_status()}
        views={(["published", "draft", "archived"] as const).map((value) => ({
          value,
          label: planStates[value].label(),
        }))}
        actions={add}
        columns={columns}
        row={(plan) => ({
          key: plan.id,
          onClick: () => setOpened(plan),
          cells: [
            <span key="name" className="truncate">
              {plan.title}
            </span>,
            kinds[plan.kind](),
            dueText(plan),
            formatRupiah(plan.amount),
          ],
        })}
        empty={{
          title: empty[list.view](),
          description: can.createPlan ? m.fee_plan_none_next() : undefined,
        }}
      />
      {(adding || editing) && (
        <PlanForm
          unit={unit}
          plan={editing}
          onClose={() => {
            setAdding(false);
            setEditing(undefined);
          }}
          onSaved={() => {
            toast.success(editing ? m.fee_plan_updated() : m.fee_plan_saved());
            setAdding(false);
            setEditing(undefined);
            list.show("draft");
            refresh();
          }}
        />
      )}
      {opened && (
        <PlanSheet
          unit={unit}
          plan={opened}
          can={can}
          onClose={() => setOpened(undefined)}
          onEdit={() => {
            setEditing(opened);
            setOpened(undefined);
          }}
          onMoved={(to) => {
            toast.success(
              to === "publish" ? m.fee_plan_published_now() : m.fee_plan_archived_now(),
            );
            setOpened(undefined);
            list.show(to === "publish" ? "published" : "archived");
            refresh();
          }}
        />
      )}
    </>
  );
}

function PlanSheet({
  unit,
  plan,
  can,
  onMoved,
  onEdit,
  onClose,
}: {
  unit: string;
  plan: FeePlan;
  can: Access;
  onMoved: (to: "publish" | "archive") => void;
  onEdit: () => void;
  onClose: () => void;
}) {
  const [asking, setAsking] = useState(false);
  const names = useQuery({
    queryKey: ["fees", unit, "plan-names"],
    queryFn: async () => {
      const [years, levels] = await Promise.all([schoolYears(unit), gradeLevels(unit)]);
      return new Map([...years, ...levels].map(({ id, name }) => [id, name]));
    },
  });
  const command = useCommand<"publish" | "archive", "publish" | "archive">({
    send: async (key, to) => {
      await movePlan(unit, key, plan, to);
      return to;
    },
    done: onMoved,
  });
  const name = (id: string) => names.data?.get(id) ?? "…";
  const levels = plan.targetScope?.gradeLevelIds;
  const terms = plan.schedule.installments;
  const state = planStates[plan.status];
  return (
    <Sheet open onOpenChange={(visible) => !visible && !command.busy && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{plan.title}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-5">
          <Badge tone={state.tone} className="self-start">
            {state.label()}
          </Badge>
          <Facts
            items={[
              {
                label: plan.kind === "spp" ? m.fee_amount_month() : m.fee_amount(),
                value: formatRupiah(plan.amount),
                strong: true,
              },
              { label: m.fee_type(), value: kinds[plan.kind]() },
              { label: m.fee_year(), value: name(plan.schoolYearId) },
              {
                label: m.fee_levels(),
                value: levels ? levels.map(name).join(", ") : m.fee_levels_all(),
              },
              { label: terms ? m.fee_paid_terms() : m.fee_due(), value: dueText(plan) },
            ]}
          />
          {terms && (
            <ol className="divide-y rounded-lg border text-sm">
              {periodsOf(plan).map((period, index) => (
                <li key={period} className="flex items-center justify-between gap-3 px-3 py-2">
                  <span>{periodText(period)}</span>
                  <span className="text-muted-foreground">
                    {shortDay(terms[index]?.dueOn ?? "")}
                  </span>
                  <span className="font-medium tabular">
                    {formatRupiah(terms[index]?.amount ?? 0)}
                  </span>
                </li>
              ))}
            </ol>
          )}
          <Failure text={command.failure} />
        </SheetBody>
        {plan.status === "draft" && (can.publishPlan || can.createPlan) && (
          <SheetFooter>
            {can.createPlan && (
              <Button disabled={command.busy} onClick={onEdit}>
                {m.fee_plan_change()}
              </Button>
            )}
            {can.publishPlan && (
              <Button
                className="sm:ml-auto"
                variant="primary"
                loading={command.busy}
                onClick={() => command.run("publish")}
              >
                {m.fee_plan_publish()}
              </Button>
            )}
          </SheetFooter>
        )}
        {plan.status === "published" && can.publishPlan && (
          <SheetFooter>
            <Button variant="ghost" disabled={command.busy} onClick={() => setAsking(true)}>
              {m.fee_plan_archive()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
      <ArchiveDialog
        name={plan.title}
        open={asking}
        onOpenChange={setAsking}
        onArchive={() => command.run("archive")}
      />
    </Sheet>
  );
}

function ArchiveDialog({
  name,
  open,
  onOpenChange,
  onArchive,
}: {
  name: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onArchive: () => void;
}) {
  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.fee_plan_archive_ask({ name })}</AlertDialogTitle>
          <AlertDialogDescription>{m.fee_plan_archive_note()}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button>{m.period_cancel()}</Button>
          </AlertDialogCancel>
          <AlertDialogAction asChild>
            <Button variant="danger" onClick={onArchive}>
              {m.fee_plan_archive()}
            </Button>
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
