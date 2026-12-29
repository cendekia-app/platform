import type { GoodsRegister, SchoolGoods } from "@cendekia/api-client/procurement";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import {
  ClipboardTextIcon,
  CubeIcon,
  PlusIcon,
  PrinterIcon,
  QrCodeIcon,
  ScanIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ExportMenu, printTable } from "~/components/data-transfer/export-menu";
import { CodeCamera } from "~/components/desk/code-camera";
import { ListState, Pager } from "~/components/directory/directory-card";
import { PrintJob } from "~/components/documents/paper";
import { PickUnit } from "~/components/states/pick-unit";
import { qrPath } from "~/lib/qr-path";

import { schoolRegister } from "../api/register";
import { day, goodsStatus, labelCode, staffName, unchecked } from "../model/register";
import { Details, Fact } from "./controls";
import {
  AddGoods,
  conditionText,
  type GoodsAction,
  GoodsForm,
  goodsVerbs,
  RoomImport,
} from "./goods-actions";

type Grants = Record<
  | "registerSchoolGoods"
  | "moveSchoolGoods"
  | "lendSchoolGoods"
  | "returnSchoolGoods"
  | "countSchoolGoods"
  | "adjustSchoolSupply"
  | "retireSchoolGoods"
  | "purchasing",
  boolean
>;
type Props = { unit: string; can: Grants };
function states() {
  return {
    ...conditionText(),
    retired: m.prc_retired(),
    low: m.prc_low(),
    lent: m.prc_lent(),
    absent: m.prc_absent(),
    available: m.prc_available(),
    overdue: m.prc_overdue(),
  };
}

function Status({ row, today }: { row: SchoolGoods; today: string }) {
  const key = goodsStatus(row, today);
  return (
    <Badge
      tone={
        ["broken", "absent", "overdue"].includes(key)
          ? "danger"
          : ["low", "repair"].includes(key)
            ? "warning"
            : "neutral"
      }
    >
      {states()[key]}
    </Badge>
  );
}

function commands(row: SchoolGoods, can: Grants): GoodsAction[] {
  if (row.retirement) return [];
  if (row.loan) return can.returnSchoolGoods ? ["return"] : [];
  const r = row.registration;
  const actions: GoodsAction[] = [];
  if (can.countSchoolGoods) actions.push("count");
  if (can.lendSchoolGoods && !r.consumable && r.condition === "good" && r.quantity)
    actions.push("lend");
  if (can.adjustSchoolSupply && r.consumable) actions.push("adjust");
  if (can.moveSchoolGoods) actions.push("move");
  if (can.retireSchoolGoods && !r.consumable) actions.push("retire");
  return actions;
}

function GoodsLabel({ row }: { row: SchoolGoods }) {
  const [printing, print] = useState(false);
  const r = row.registration;
  const qr = qrPath(r.code);
  const code = (
    <svg
      role="img"
      aria-label={m.prc_label()}
      viewBox={`0 0 ${qr.size} ${qr.size}`}
      className="doc-label-qr size-24 shrink-0 bg-white p-2 text-black"
      shapeRendering="crispEdges"
    >
      <path d={qr.path} fill="currentColor" />
    </svg>
  );
  return (
    <>
      <div className="flex flex-wrap items-center gap-3 rounded-xl bg-subtle p-3">
        {code}
        <Button onClick={() => print(true)}>
          <PrinterIcon />
          {m.prc_print_label()}
        </Button>
      </div>
      {printing && (
        <PrintJob onDone={() => print(false)}>
          <article className="doc-sheet doc-a4-labels doc-font-arial">
            <section className="doc-label">
              {code}
              <p className="doc-card-number wrap-anywhere">{r.code}</p>
            </section>
          </article>
        </PrintJob>
      )}
    </>
  );
}
function GoodsDetail({
  row,
  data,
  can,
  close,
  open,
}: {
  row: SchoolGoods;
  data: GoodsRegister;
  can: Grants;
  close: () => void;
  open: (a: GoodsAction) => void;
}) {
  const r = row.registration;
  const staff = (id: string) => staffName(data.staff, id) || m.prc_no_staff();
  const buttons = useMemo(() => {
    const actions = commands(row, can);
    const names = goodsVerbs();
    return actions.length ? (
      <div className="flex w-full flex-wrap gap-2">
        {actions.map((a, i) => (
          <Button
            key={a}
            onClick={() => open(a)}
            variant={!i && a !== "retire" ? "primary" : "secondary"}
          >
            {!i && <CubeIcon />}
            {names[a]}
          </Button>
        ))}
      </div>
    ) : null;
  }, [row, can, open]);
  return (
    <Details title={r.item} close={close} actions={buttons}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <strong>{r.code}</strong>
        <Status row={row} today={data.today} />
      </div>
      <dl className="grid grid-cols-2 gap-4">
        <Fact label={m.prc_room()}>{r.room}</Fact>
        <Fact label={m.prc_staff()}>{staff(r.custodianId)}</Fact>
        <Fact label={m.prc_source()}>{r.source}</Fact>
        <Fact label={m.prc_year()}>{r.year}</Fact>
        {goodsStatus(row, data.today) !== r.condition && !r.consumable && (
          <Fact label={m.prc_condition()}>{conditionText()[r.condition]}</Fact>
        )}
        <Fact label={m.prc_counted()}>
          {row.countedOn ? day(row.countedOn) : m.prc_uncounted()}
        </Fact>
        {r.consumable && <Fact label={m.prc_stock()}>{formatNumber(r.quantity)}</Fact>}
        {r.consumable && <Fact label={m.prc_minimum()}>{formatNumber(r.minimum)}</Fact>}
        <Fact label={m.prc_note()}>{row.note}</Fact>
        {row.loan && (
          <>
            <Fact label={m.prc_borrower()}>{staff(row.loan.borrowerId)}</Fact>
            <Fact label={m.prc_lent_on()}>{row.lentOn && day(row.lentOn)}</Fact>
            <Fact label={m.prc_due_on()}>{day(row.loan.dueOn)}</Fact>
          </>
        )}
      </dl>
      {row.retirement ? (
        <>
          <dl className="grid gap-3">
            <Fact label={m.prc_retire_ref()}>{row.retirement.reference}</Fact>
            <Fact label={m.prc_retire_reason()}>{row.retirement.reason}</Fact>
            <Fact label={m.prc_retired_on()}>{row.retiredOn && day(row.retiredOn)}</Fact>
          </dl>
          <Button
            onClick={() =>
              printTable(m.prc_retire_title(), {
                header: [
                  m.prc_receipt_ref(),
                  m.prc_code(),
                  m.prc_item(),
                  m.prc_room(),
                  m.prc_condition(),
                  m.prc_retire_reason(),
                  m.prc_retired_on(),
                ],
                rows: [
                  [
                    row.retirement?.reference ?? "",
                    r.code,
                    r.item,
                    r.room,
                    conditionText()[r.condition],
                    row.retirement?.reason ?? "",
                    row.retiredOn ? day(row.retiredOn) : "",
                  ],
                ],
              })
            }
          >
            <PrinterIcon />
            {m.prc_print_record()}
          </Button>
        </>
      ) : (
        <GoodsLabel row={row} />
      )}
    </Details>
  );
}

function goodsExport(data: GoodsRegister, shown: SchoolGoods[], room: string, filter: string) {
  const today = data.today;
  const labels = states();
  return (
    <ExportMenu
      subject={
        room !== "*" ? m.prc_kir() : filter === "supply" ? m.prc_stock_report() : m.prc_kib()
      }
      filtered={shown.length !== data.items.length}
      table={(filtered) => ({
        header: [
          m.prc_code(),
          m.prc_item(),
          m.prc_room(),
          m.prc_staff(),
          m.prc_source(),
          m.prc_year(),
          m.prc_condition(),
          m.prc_state(),
          m.prc_stock(),
          m.prc_minimum(),
          m.prc_counted(),
          m.prc_receipt_ref(),
        ],
        text: [0],
        rows: (filtered ? shown : data.items).map((g) => {
          const r = g.registration;
          return [
            r.code,
            r.item,
            r.room,
            staffName(data.staff, r.custodianId) ?? m.prc_no_staff(),
            r.source,
            r.year,
            conditionText()[r.condition],
            labels[goodsStatus(g, today)],
            r.quantity,
            r.consumable ? r.minimum : "",
            g.countedOn ? day(g.countedOn) : "",
            g.retirement?.reference ?? "",
          ];
        }),
      })}
    />
  );
}
function GoodsRows({
  items,
  data,
  show,
  reset,
}: {
  items: SchoolGoods[];
  data: GoodsRegister;
  show: (row: SchoolGoods) => void;
  reset: () => void;
}) {
  const today = data.today;
  const clear = useMemo(() => <Button onClick={reset}>{m.prc_clear()}</Button>, [reset]);
  const empty = useMemo(() => <EmptyState title={m.prc_no_results()} action={clear} />, [clear]);
  return (
    <DataList
      columns={[
        { label: m.prc_item(), main: true },
        { label: m.prc_room(), hide: "@xl" },
        { label: m.prc_staff(), hide: "@3xl", width: "w-44" },
        { label: m.prc_stock(), align: "right", hide: "@2xl" },
        { label: m.prc_state(), align: "right", width: "w-40", hide: "@lg" },
      ]}
      rows={items.map((g) => {
        const r = g.registration;
        return {
          key: g.id,
          onClick: () => show(g),
          cells: [
            <div className="grid min-w-0 gap-1 wrap-anywhere" key="item">
              <span className="font-medium">{r.item}</span>
              <span className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
                <QrCodeIcon />
                {r.code}
                <span className="@xl:hidden">{r.room}</span>
              </span>
              <span className="@lg:hidden">
                <Status row={g} today={today} />
              </span>
            </div>,
            r.room,
            staffName(data.staff, r.custodianId) || m.prc_no_staff(),
            formatNumber(r.quantity),
            <Status key="status" row={g} today={today} />,
          ],
        };
      })}
      empty={empty}
    />
  );
}
function Items({ data, show }: { data: GoodsRegister; show: (row: SchoolGoods) => void }) {
  const [search, find] = useState("");
  const [filter, choose] = useState("all");
  const [room, place] = useState("*");
  const [start, page] = useState(0);
  const today = data.today;
  const rooms = [...new Set(data.items.map((g) => g.registration.room))].toSorted();
  const shown = data.items.filter((g) => {
    const r = g.registration;
    const matches =
      filter === "all" ||
      (filter === "unchecked" && unchecked(g, today)) ||
      (filter === "equipment" && !r.consumable && !g.retirement) ||
      (filter === "supply" && r.consumable) ||
      filter === goodsStatus(g, today);
    return (
      matches &&
      (room === "*" || r.room === room) &&
      [r.item, r.code, r.room].join(" ").toLowerCase().includes(search.trim().toLowerCase())
    );
  });
  const labels = states();
  const filters = {
    all: m.prc_all(),
    equipment: m.prc_equipment(),
    supply: m.prc_supply(),
    unchecked: m.prc_uncounted(),
    ...labels,
  };
  const options = (
    <>
      <Select
        aria-label={m.prc_room()}
        value={room}
        onValueChange={(v) => {
          place(v);
          page(0);
        }}
        options={[
          { label: m.prc_rooms(), value: "*" },
          ...rooms.map((r) => ({ label: r, value: r })),
        ]}
      />
      <Select
        aria-label={m.prc_goods_filter()}
        value={filter}
        onValueChange={(v) => {
          choose(v);
          page(0);
        }}
        options={Object.entries(filters).map(([value, label]) => ({ value, label }))}
      />
    </>
  );
  return (
    <>
      <Toolbar
        inset
        search={search}
        onSearch={(value) => {
          find(value);
          page(0);
        }}
        placeholder={m.prc_goods_search()}
        filters={options}
        actions={goodsExport(data, shown, room, filter)}
      />
      <GoodsRows
        items={shown.slice(start, start + 20)}
        data={data}
        show={show}
        reset={() => {
          choose("all");
          place("*");
          find("");
          page(0);
        }}
      />
      <Pager
        previous={start ? () => page(start - 20) : undefined}
        next={shown.length > start + 20 ? () => page(start + 20) : undefined}
      />
    </>
  );
}
const icon = <CubeIcon />;
function Register({ unit, can, data }: { data: GoodsRegister } & Props) {
  const client = useQueryClient();
  const [action, open] = useState<"add" | "import" | GoodsAction>();
  const [selected, show] = useState<SchoolGoods>();
  const current = action ? selected : data.items.find((g) => g.id === selected?.id);
  const [scan, camera] = useState(false);
  const today = data.today;
  const refresh = () => client.invalidateQueries({ queryKey: ["procurement", unit, "goods"] });
  const props = {
    api: schoolRegister(unit),
    data,
    today,
    close: () => {
      open(undefined);
      void refresh();
    },
    done: (text: string) => {
      open(undefined);
      show(undefined);
      toast.success(text);
      void refresh();
    },
  };
  const add = useMemo(
    () =>
      can.registerSchoolGoods && (
        <Button variant="primary" onClick={() => open("add")}>
          <PlusIcon />
          {m.prc_register()}
        </Button>
      ),
    [can.registerSchoolGoods],
  );
  const has = data.items.length > 0;
  const tools = (
    <>
      {can.registerSchoolGoods && (
        <Button onClick={() => open("import")}>
          <ClipboardTextIcon />
          {m.prc_import()}
        </Button>
      )}
      {has && (
        <>
          <Button onClick={() => camera(!scan)}>
            <ScanIcon />
            {m.prc_scan()}
          </Button>
          {add && <div className="hidden sm:contents">{add}</div>}
        </>
      )}
    </>
  );
  return (
    <Page>
      <PageHeader title={m.prc_goods()} actions={tools} />
      <Block>
        <Card>
          {!has ? (
            <EmptyState icon={icon} title={m.prc_empty_goods()} action={add} />
          ) : (
            <>
              {scan && (
                <CardBody>
                  <CodeCamera
                    label={m.prc_scan()}
                    accept={labelCode}
                    onClose={() => camera(false)}
                    onDenied={() => {
                      camera(false);
                      toast.error(m.prc_camera_denied());
                    }}
                    onRead={(code) => {
                      camera(false);
                      const row = data.items.find((g) => g.registration.code === code);
                      if (row) show(row);
                      else toast.error(m.prc_unknown_code());
                    }}
                  />
                </CardBody>
              )}
              <Items data={data} show={show} />
            </>
          )}
        </Card>
      </Block>
      {has && add && <ActionDock>{add}</ActionDock>}
      {current && (
        <GoodsDetail
          row={current}
          can={can}
          data={data}
          close={() => show(undefined)}
          open={(which) => {
            show(current); // the form acts on the row its person read
            open(which);
          }}
        />
      )}
      {action === "import" && <RoomImport {...props} />}
      {action === "add" ? (
        <AddGoods unit={unit} purchasing={can.purchasing} {...props} />
      ) : action && action !== "import" && current ? (
        <GoodsForm {...props} row={current} action={action} />
      ) : null}
    </Page>
  );
}

function Goods({ unit, can }: Props) {
  const query = useQuery({
    queryKey: ["procurement", unit, "goods"],
    queryFn: schoolRegister(unit).goods,
    gcTime: 0,
  });
  return (
    <ListState query={query} explain={errorMessage}>
      {(data) => <Register unit={unit} can={can} data={data} />}
    </ListState>
  );
}

export function GoodsPage({ unit, can }: { unit: string | null; can: Grants }) {
  return unit ? <Goods key={unit} unit={unit} can={can} /> : <PickUnit title={m.prc_goods()} />;
}
