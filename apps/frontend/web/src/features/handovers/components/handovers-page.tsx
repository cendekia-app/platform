import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { AvatarStack } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Tag } from "@cendekia/ui/components/tag";
import { ListBulletIcon, Squares2X2Icon } from "@heroicons/react/16/solid";
import { ArrowRightIcon, FunnelIcon, PlusIcon } from "@heroicons/react/20/solid";
import { Link } from "@tanstack/react-router";
import { useMemo, useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";

import { demoHandovers } from "../hooks/demo-handovers";
import { stages, type Handover, type HandoverRepository } from "../model/handover-repository";
import { CountSheet, ManualSheet } from "./count-sheet";
import { columns, HandoverCard } from "./handover-card";
import { LiveHandovers, type Actions } from "./live-handovers";

export function HandoversPage({ canAct, unit, ...actions }: Actions & { unit?: string | null }) {
  const [repository] = useState(() =>
    import.meta.env.VITE_API_MOCK === "true" ? demoHandovers() : null,
  );
  return repository ? (
    <Board repository={repository} canAct={canAct} />
  ) : unit ? (
    <LiveHandovers unit={unit} canAct={canAct} {...actions} />
  ) : (
    <Page>
      <PageHeader title={m.nav_handovers()} />
      <Block>
        <Card className="p-5">{m.handover_live()}</Card>
      </Block>
    </Page>
  );
}

export function Board({ repository, canAct }: { repository: HandoverRepository; canAct: boolean }) {
  const [rows, setRows] = useState(() => repository.list());
  const [view, setView] = useState<"board" | "list">("board");
  const [open, setOpen] = useState<string | null>(null);
  const [lateOnly, setLateOnly] = useState(false);
  const late = rows.filter((r) => r.late);
  const shown = lateOnly ? late : rows;
  const selected = rows.find((r) => r.id === open);
  const date = formatDate(repository.date, { weekday: true });
  const close = () => setOpen(null);

  const viewOptions = useMemo(
    () => [
      {
        value: "board" as const,
        label: (
          <>
            <Squares2X2Icon className="size-4" aria-hidden />
            {m.handover_board()}
          </>
        ),
      },
      {
        value: "list" as const,
        label: (
          <>
            <ListBulletIcon className="size-4" aria-hidden />
            {m.handover_list()}
          </>
        ),
      },
    ],
    [],
  );

  const headerActions = useMemo(
    () => (
      <>
        <span className="mr-1 hidden @3xl:block">
          <AvatarStack names={rows.map((r) => r.teacher)} max={4} size="md" />
        </span>
        <Segmented
          className="min-w-fit flex-wrap justify-center pointer-coarse:[&_button]:h-11"
          label={m.nav_handovers()}
          value={view}
          onChange={setView}
          options={viewOptions}
        />
        <Button
          variant="secondary"
          aria-pressed={lateOnly}
          disabled={!late.length && !lateOnly}
          onClick={() => setLateOnly((v) => !v)}
        >
          <FunnelIcon />
          {m.handover_late()} <span className="text-muted-foreground tabular">{late.length}</span>
        </Button>
        {canAct && (
          <Button variant="primary" onClick={() => setOpen("manual")}>
            <PlusIcon />
            {m.nav_handovers()}
          </Button>
        )}
        <Button variant="secondary" asChild>
          <Link to="/savings/closing" search={true}>
            {m.handover_close_day()}
            <ArrowRightIcon />
          </Link>
        </Button>
      </>
    ),
    [rows, view, viewOptions, lateOnly, late.length, canAct],
  );

  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_handovers()}
        meta={[date, m.handover_due()]}
        actions={headerActions}
      />
      <Block>
        {view === "board" ? (
          <Columns shown={shown} setOpen={setOpen} />
        ) : (
          <Card>
            <ul className="divide-y">
              {shown.map((row) => (
                <li key={row.id}>
                  <HandoverCard list row={row} onOpen={() => setOpen(row.id)} />
                </li>
              ))}
            </ul>
          </Card>
        )}
      </Block>
      {selected && (
        <CountSheet
          key={selected.id}
          row={selected}
          date={date}
          close={close}
          compare={canAct ? (n) => setRows(repository.compare(selected.id, n)) : undefined}
        />
      )}
      {open === "manual" && canAct && (
        <ManualSheet
          close={close}
          add={(input) => {
            setRows(repository.add(input));
            setLateOnly(false);
            close();
          }}
        />
      )}
    </Page>
  );
}

function Columns({ shown, setOpen }: { shown: Handover[]; setOpen: (id: string) => void }) {
  return (
    <div className="grid gap-3 @xl:grid-cols-2 @5xl:grid-cols-4">
      {stages.map((stage) => {
        const items = shown.filter(
          (r) => r.status === stage || (stage === "to-count" && r.status === "matched"),
        );
        const [label, hint, dot] = columns[stage];
        const total = items.reduce((sum, r) => sum + (r.result?.amount ?? 0), 0);
        return (
          <section key={stage} className="flex min-w-0 flex-col rounded-xl bg-muted p-1.5">
            <header className="mx-1.5 mb-1.5 flex h-10 items-center gap-2 text-sm">
              <span aria-hidden className={"size-2 shrink-0 rounded-full " + dot} />
              <h2 className="truncate font-medium text-foreground">{label()}</h2>
              <Tag className="bg-card">{items.length}</Tag>
              <span className="ms-auto text-xs text-muted-foreground tabular">
                {stage === "to-count" ? m.handover_blind() : formatRupiah(total)}
              </span>
            </header>
            <div className="flex min-h-40 flex-1 flex-col gap-2">
              {items.map((row) => (
                <HandoverCard key={row.id} row={row} onOpen={() => setOpen(row.id)} />
              ))}
              {!items.length && (
                <p className="grid flex-1 place-items-center rounded-lg border border-dashed border-border-strong text-xs text-faint-foreground">
                  {m.handover_empty()}
                </p>
              )}
            </div>
            <p className="px-2 pt-2.5 pb-1 text-xs text-faint-foreground">{hint()}</p>
          </section>
        );
      })}
    </div>
  );
}
