import type { AidRecord } from "@cendekia/api-client/affairs";
import { formatDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { HandCoinsIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { allPages } from "~/api/all-pages";
import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { PickUnit } from "~/components/states/pick-unit";
import { useRepositories } from "~/providers/repositories";

import { keys } from "../hooks/affairs-api";
import { sources, type Stage, stageOf, stages } from "../model/aid";
import { AidPaste, type PasteResult } from "./aid-paste";
import { AidSheet } from "./aid-sheet";

type Props = { unit: string | null; canWrite: boolean };

/** Who was proposed for aid and where each one is stuck. Only the office and a principal open it (spec 0042 FR-018). */
export function AidPage({ unit, canWrite }: Props) {
  if (!unit) return <PickUnit title={m.nav_aid()} />;
  return <Register key={`${unit}:${canWrite}`} {...{ unit, canWrite }} />;
}

type Asking = { kind: "add" } | { kind: "paste" } | { kind: "read" | "edit"; one: AidRecord };

const isStage = (value: string): value is Stage => value in stages;
const day = (on?: string) => (on ? formatDate(new Date(on)) : m.aff_aid_not_reported());

function Register({ unit, canWrite }: { unit: string; canWrite: boolean }) {
  const client = useQueryClient();
  const { affairs } = useRepositories();
  const [asking, ask] = useState<Asking>();
  const [stage, setStage] = useState<Stage>();
  const [refused, setRefused] = useState<PasteResult["failed"]>([]);
  // shortcut: the whole register is read at once; filter on the server once a school keeps thousands of records.
  const query = useQuery({
    queryKey: keys.aid(unit),
    queryFn: () => allPages((next) => affairs.aid(unit, next)),
    gcTime: 0,
  });
  const records = query.data ?? [];
  const empty = query.data?.length === 0;
  const close = () => ask(undefined);
  const refresh = () => void client.invalidateQueries({ queryKey: keys.aid(unit) });
  const done = (message: string) => {
    refresh();
    close();
    toast.success(message);
  };
  const pasted = ({ saved, failed }: PasteResult) => {
    refresh();
    close();
    setRefused(failed);
    if (saved) toast.success(m.aff_aid_pasted({ count: formatNumber(saved) }));
  };
  function dialog() {
    switch (asking?.kind) {
      case "add":
        return <AidSheet unit={unit} onSaved={() => done(m.aff_aid_added())} onClose={close} />;
      case "paste":
        return <AidPaste unit={unit} records={records} onSaved={pasted} onClose={close} />;
      case "read":
        return (
          <Reader
            one={asking.one}
            onEdit={canWrite ? () => ask({ kind: "edit", one: asking.one }) : undefined}
            onClose={close}
          />
        );
      case "edit":
        return (
          <AidSheet
            unit={unit}
            one={asking.one}
            onSaved={() => done(m.aff_aid_saved())}
            onClose={() => {
              refresh();
              close();
            }}
          />
        );
      default:
        return null;
    }
  }
  const add = canWrite && (
    <Button variant="primary" onClick={() => ask({ kind: "add" })}>
      <PlusIcon aria-hidden />
      {m.aff_aid_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_aid()}
        actions={
          canWrite && (
            <>
              {records.some((one) => one.decision === "pending") && (
                <Button onClick={() => ask({ kind: "paste" })}>{m.aff_aid_paste()}</Button>
              )}
              <span className="contents max-sm:hidden">{add}</span>
            </>
          )
        }
      />
      <Block className="flex flex-col gap-3">
        <p className="text-sm text-muted-foreground">{m.aff_aid_private()}</p>
        {refused.length > 0 && (
          <div role="alert" className="text-sm text-destructive-ink">
            <p className="font-medium">{m.aff_aid_not_saved()}</p>
            <ul>
              {refused.map(({ id, name, reason }) => (
                <li key={id}>{`${name}: ${reason}`}</li>
              ))}
            </ul>
          </div>
        )}
        {!empty && query.data && (
          <StageFilter records={records} stage={stage} setStage={setStage} />
        )}
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<HandCoinsIcon />}
                  title={m.aff_aid_empty()}
                  description={canWrite ? m.aff_aid_empty_hint() : undefined}
                />
              ) : undefined
            }
          >
            {(all) => (
              <Records
                items={stage ? all.filter((one) => stageOf(one) === stage) : all}
                onOpen={(one) => ask({ kind: "read", one })}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {add && <ActionDock>{add}</ActionDock>}
      {dialog()}
    </Page>
  );
}

function StageFilter({
  records,
  stage,
  setStage,
}: {
  records: readonly AidRecord[];
  stage: Stage | undefined;
  setStage: (value: Stage | undefined) => void;
}) {
  return (
    <Select
      aria-label={m.aff_aid_stage()}
      className="sm:w-64"
      value={stage ?? "all"}
      onValueChange={(value) => setStage(isStage(value) ? value : undefined)}
      options={[
        {
          value: "all",
          label: m.aff_aid_stage_all({ count: formatNumber(records.length) }),
        },
        ...Object.keys(stages)
          .filter(isStage)
          .map((value) => ({
            value,
            label: `${stages[value]()} (${formatNumber(records.filter((one) => stageOf(one) === value).length)})`,
          })),
      ]}
    />
  );
}

function Records({
  items,
  onOpen,
}: {
  items: readonly AidRecord[];
  onOpen: (one: AidRecord) => void;
}) {
  if (!items.length) return <p className="p-4 text-sm">{m.aff_aid_stage_empty()}</p>;
  return (
    <DataList
      columns={[
        { label: m.aff_pupil(), main: true },
        { label: m.aff_aid_period(), width: "w-28", hide: "@lg" },
        // Strong keeps the stage on a phone, where only one more column fits.
        { label: m.aff_aid_stage(), width: "w-40", strong: true },
        { label: m.aff_aid_proposed_on(), width: "w-36", hide: "@xl" },
        { label: m.aff_aid_decided_on(), width: "w-36", hide: "@2xl" },
        { label: m.aff_aid_active_on(), width: "w-36", hide: "@3xl" },
        { label: m.aff_aid_received_on(), width: "w-36", hide: "@3xl" },
      ]}
      rows={items.map((one) => ({
        key: one.id,
        onClick: () => onOpen(one),
        cells: [
          one.name || m.aff_gone(),
          one.period,
          stages[stageOf(one)](),
          day(one.proposedOn),
          day(one.decidedOn),
          day(one.activeOn),
          day(one.receivedOn),
        ],
      }))}
    />
  );
}

function Reader({
  one,
  onEdit,
  onClose,
}: {
  one: AidRecord;
  onEdit: (() => void) | undefined;
  onClose: () => void;
}) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{one.name || m.aff_gone()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <Facts
            items={[
              { label: m.aff_aid_nisn(), value: one.nisn || m.aff_aid_nisn_unchecked() },
              { label: m.aff_aid_source(), value: sources[one.source]() },
              { label: m.aff_aid_period(), value: one.period },
              { label: m.aff_aid_stage(), value: stages[stageOf(one)]() },
              { label: m.aff_aid_ground(), value: one.ground },
              { label: m.aff_aid_proposed_on(), value: day(one.proposedOn) },
              { label: m.aff_aid_decided_on(), value: day(one.decidedOn) },
              {
                label: m.aff_aid_amount(),
                value: one.amount ? formatRupiah(one.amount) : m.aff_aid_not_reported(),
              },
              { label: m.aff_aid_active_on(), value: day(one.activeOn) },
              { label: m.aff_aid_received_on(), value: day(one.receivedOn) },
            ]}
          />
        </SheetBody>
        {onEdit && (
          <SheetFooter>
            <Button className="sm:ml-auto" variant="primary" onClick={onEdit}>
              {m.tt_edit()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
