import type { GateBook, GateRow } from "@cendekia/api-client/security";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Page, PageHeader, Block } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import {
  ArrowClockwiseIcon,
  IdentificationBadgeIcon,
  PlusIcon,
  ShieldCheckIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { shortPlainDay } from "~/lib/day-text";

import { gate } from "../api/book";
import {
  active,
  available,
  dutyState,
  hour,
  passCode,
  sectionOf,
  timeAt,
  work,
  type Grants,
  type Action,
  type Section,
} from "../model/register";
import { category, EntryDialog, label, person, purpose, saved } from "./actions";

type Props = { unit: string; can: Grants; account?: string };
type Sheet = { action: Action | "pass"; id?: string };
const headings = {
  visits: m.sec_visits,
  duties: m.sec_duties,
  leaves: m.sec_leaves,
  incidents: m.sec_incidents,
};
const empty = {
  visits: m.sec_no_visits,
  duties: m.sec_no_duties,
  leaves: m.sec_no_leaves,
  incidents: m.sec_no_incidents,
};
const status = {
  cancelled: m.sec_cancelled,
  planned: m.sec_planned,
  closed: m.sec_closed,
  on_duty: m.sec_on_duty,
};

function details(book: GateBook, row: GateRow) {
  const e = row.record;
  if (e.duty)
    return {
      title: book.office ? person(book, e.duty.officerId) : m.sec_duties(),
      info: shortPlainDay(e.duty.day) + ", " + hour(e.duty.start) + "–" + hour(e.duty.end),
      state: status[dutyState(book, e)](),
    };
  if (e.incident)
    return {
      title: category[e.incident.category]() + " — " + e.incident.place,
      info: e.incident.action,
      state: e.closed ? m.sec_resolved() : m.sec_pending(),
    };
  if (e.studentId)
    return {
      title: row.student ?? m.sec_child_unknown(),
      info: row.name ? m.sec_allowed() + " — " + row.name : "",
      state:
        e.outcome === "cancelled"
          ? m.sec_cancelled()
          : e.closed
            ? m.sec_picked_up()
            : m.sec_waiting(),
    };
  return {
    title: row.name ?? m.sec_missing(),
    info: [purpose[e.purpose!](), person(book, e.hostId!), passCode(e)].join(" / "),
    state: e.closed ? m.sec_left() : m.sec_inside(),
  };
}

function Pass({ row, book, close }: { row: GateRow; book: GateBook; close: () => void }) {
  const e = row.record;
  return (
    <Dialog
      open
      onOpenChange={(v) => {
        if (!v) close();
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.sec_pass()}</DialogTitle>
          <DialogDescription>{m.sec_pass_hint()}</DialogDescription>
        </DialogHeader>
        <DialogBody>
          <div className="flex flex-col items-center gap-3 rounded-xl bg-subtle p-5 text-center">
            <IdentificationBadgeIcon size={40} aria-hidden />
            <strong className="text-2xl tracking-wider tabular-nums">{passCode(e)}</strong>
            <p className="font-medium wrap-anywhere">{person(book, e.hostId!)}</p>
            <p className="text-sm">
              {purpose[e.purpose!]()} / {shortPlainDay(e.opened.slice(0, 10))}, {timeAt(e.opened)}
            </p>
          </div>
        </DialogBody>
      </DialogContent>
    </Dialog>
  );
}

type ListProps = { book: GateBook; can: Grants; edit: (next: Sheet) => void; section: Section };
function Line({ book, row, edit, can }: { row: GateRow } & Omit<ListProps, "section">) {
  const { title, info, state } = details(book, row);
  const e = row.record;
  const actions = available(book, can, row);
  const pass = e.hostId && !e.closed && row.name;
  return (
    <li className="flex flex-col gap-3 py-4 first:pt-1 last:pb-0 sm:flex-row sm:items-center">
      <div className="min-w-0 flex-1 space-y-1.5 wrap-anywhere">
        <div className="flex flex-wrap items-center gap-2">
          <strong className="text-sm font-medium">{title}</strong>
          <Badge tone={active(book, row) ? "info" : "neutral"}>{state}</Badge>
        </div>
        {info && <p className="text-sm">{info}</p>}
        {e.followUp && (
          <p className="text-sm">
            {m.sec_follow_up()} — {e.followUp}
          </p>
        )}
        {!e.duty && (
          <p className="text-xs text-muted-foreground tabular-nums">
            {shortPlainDay(e.opened.slice(0, 10))}, {timeAt(e.opened)}
            {e.closed && " – " + timeAt(e.closed)}
          </p>
        )}
      </div>
      {(pass || actions.length > 0) && (
        <div className="flex flex-wrap gap-2">
          {pass && (
            <Button onClick={() => edit({ action: "pass", id: e.id })}>
              <IdentificationBadgeIcon />
              {m.sec_pass()}
            </Button>
          )}
          {actions.map((action) => (
            <Button key={action} onClick={() => edit({ action, id: e.id })}>
              {label[action]()}
            </Button>
          ))}
        </div>
      )}
    </li>
  );
}
const shield = <ShieldCheckIcon />;
function Register({ section, book, can, edit }: ListProps) {
  const [query, search] = useState("");
  const [start, move] = useState(0);
  const [filter, show] = useState<"all" | "open">("all");
  const entries = book.rows.filter((row) => sectionOf(row.record) === section);
  if (!entries.length)
    return (
      <EmptyState
        icon={shield}
        title={empty[section]()}
        description={section === "duties" && !book.office ? m.sec_standby() : undefined}
      />
    );
  const current = entries.filter((row) => active(book, row));
  const list = entries.filter(
    (row) =>
      (filter === "all" || active(book, row)) &&
      Object.values(details(book, row))
        .join(" ")
        .toLowerCase()
        .includes(query.trim().toLowerCase()),
  );
  const rows = list.toSorted((a, b) => Number(active(book, b)) - Number(active(book, a)));
  const filterBar = () =>
    book.office && (
      <Segmented
        label={m.prc_state()}
        value={filter}
        onChange={(v) => {
          show(v);
          move(0);
        }}
        options={[
          { value: "all", label: m.sec_all() },
          { value: "open", label: m.sec_open(), count: current.length },
        ]}
      />
    );
  const offset = start >= rows.length ? 0 : start;
  return (
    <>
      <Toolbar
        inset
        search={query}
        onSearch={(q) => {
          search(q);
          move(0);
        }}
        placeholder={m.sec_search()}
        actions={filterBar()}
      />
      {rows.length ? (
        <CardBody>
          <ul className="divide-y">
            {rows.slice(offset, offset + 20).map((row) => (
              <Line key={row.record.id} {...{ row, can, edit, book }} />
            ))}
          </ul>
        </CardBody>
      ) : (
        <EmptyState icon={shield} title={m.sec_no_match()} />
      )}
      <Pager
        previous={offset ? () => move(offset - 20) : undefined}
        next={offset + 20 < rows.length ? () => move(offset + 20) : undefined}
      />
    </>
  );
}
function initial(book: GateBook): Section {
  if (book.onDuty) return "visits";
  return !book.office || !book.rows.some((r) => !!r.record.duty && active(book, r))
    ? "duties"
    : "visits";
}
const keyOf = (p: Props) => ["gate-book", p.unit, p.account];
function Changes({
  book,
  unit,
  can,
  sheet,
  current,
  close,
  action,
  refresh,
  edit,
}: {
  book: GateBook;
  unit: string;
  can: Grants;
  sheet?: Sheet;
  current?: GateRow;
  close: () => void;
  action?: Action;
  refresh: () => Promise<void>;
  edit: (sheet: Sheet) => void;
}) {
  return (
    <>
      {sheet?.action === "pass" && current?.name && (
        <Pass row={current} book={book} close={close} />
      )}
      {sheet &&
        sheet.action !== "pass" &&
        (!sheet.id
          ? sheet.action === action
          : current && available(book, can, current).some((a) => a === sheet.action)) && (
          <EntryDialog
            unit={unit}
            action={sheet.action}
            book={book}
            row={current}
            close={close}
            done={(result) => {
              const done = sheet.action;
              if (done === "pass") return;
              close();
              toast.success(saved[done]());
              void refresh().then(() => {
                return done === "visit" && edit({ action: "pass", id: result.id });
              });
            }}
          />
        )}
    </>
  );
}
function GateDesk({ book, ...props }: Props & { book: GateBook }) {
  const { unit, can } = props;
  const client = useQueryClient();
  const [tab, set] = useState<Section>(() => initial(book));
  const [sheet, edit] = useState<Sheet>();
  const current = book.rows.find((r) => r.record.id === sheet?.id);
  const section = book.office || book.onDuty ? tab : "duties";
  const action = work(book, can, section);
  const add = action && (
    <Button variant="primary" onClick={() => edit({ action })}>
      <PlusIcon />
      {label[action]()}
    </Button>
  );
  const refresh = () => client.invalidateQueries({ queryKey: keyOf(props) });
  const tabs: Section[] = ["visits", "leaves", "incidents", "duties"];
  const total = book.rows.filter(
    (row) => sectionOf(row.record) === "visits" && !row.record.closed,
  ).length;
  const close = () => edit(undefined);
  const pickupLink = () =>
    can.pickup && (
      <Link className="text-primary-ink underline" to="/preschool/pickup" search={{ unit }}>
        {m.sec_pickup()}
      </Link>
    );
  const permit = section === "leaves" && book.preschool;
  return (
    <Page>
      <PageHeader
        title={m.sec_title()}
        actions={
          <>
            <Button onClick={() => void refresh()}>
              <ArrowClockwiseIcon />
              {m.sec_refresh()}
            </Button>
            <div className="hidden sm:contents">{add}</div>
          </>
        }
      />
      {(book.office || book.onDuty) && (
        <Block>
          <Segmented
            label={m.sec_title()}
            value={section}
            onChange={set}
            options={tabs.map((value) => ({ value, label: headings[value]() }))}
          />
        </Block>
      )}
      {section === "visits" && total > 0 && (
        <Block>
          <p className="text-sm font-medium">
            {m.sec_inside()} <span className="tabular-nums">{formatNumber(total)}</span>
          </p>
        </Block>
      )}
      <Block>
        <Card>
          {permit ? (
            <EmptyState
              title={m.sec_permit()}
              icon={shield}
              description={!can.pickup ? m.sec_supervise() : undefined}
              action={pickupLink()}
            />
          ) : (
            <Register key={section} {...{ section, can, book, edit }} />
          )}
        </Card>
      </Block>
      {add && <ActionDock>{add}</ActionDock>}
      <Changes {...{ book, unit, can, sheet, current, close, action, refresh, edit }} />
    </Page>
  );
}
function GatePage(props: Props) {
  const query = useQuery({
    queryKey: keyOf(props),
    queryFn: gate(props.unit).book,
    gcTime: 0,
    refetchInterval: 60000,
    refetchOnWindowFocus: true,
  });
  return (
    <ListState query={query} explain={errorMessage}>
      {(book) => <GateDesk {...props} book={book} />}
    </ListState>
  );
}
export function GateBookPage({ unit, ...props }: Omit<Props, "unit"> & { unit: string | null }) {
  return unit ? (
    <GatePage {...props} key={unit + props.account} unit={unit} />
  ) : (
    <PickUnit title={m.sec_title()} />
  );
}
