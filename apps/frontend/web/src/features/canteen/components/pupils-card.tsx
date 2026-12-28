import type { PocketPupil } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { BulkBar } from "@cendekia/ui/components/bulk-bar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useState } from "react";

import { classesOf, filterPupils, whoLeft } from "../model/pupils";

const shownAtOnce = 50;
const everybody = "all";
const nobody: ReadonlySet<string> = new Set();

const columns: DataColumn[] = [
  { label: m.lvo_pupil(), main: true },
  { label: m.aff_class(), width: "w-24", hide: "@xl" },
  { label: m.pkt_spent_today(), width: "w-36", align: "right", hide: "@2xl" },
  { label: m.pkt_balance(), width: "w-32", align: "right", strong: true },
];

/** Every pupil with pocket money. Several can be ticked and get one record together (0070 UX-004). */
export function PupilsCard({
  pupils,
  canRecord,
  onOpen,
  onRecord,
}: {
  pupils: readonly PocketPupil[];
  canRecord: boolean;
  onOpen: (pupil: PocketPupil) => void;
  onRecord: (way: "in" | "out", pupils: PocketPupil[], done: () => void) => void;
}) {
  const [search, setSearch] = useState("");
  const [group, setGroup] = useState("");
  const [shown, show] = useState(shownAtOnce);
  const [picked, pick] = useState(nobody);
  const found = filterPupils(pupils, search, group);
  const record = (way: "in" | "out") =>
    onRecord(
      way,
      pupils.filter(({ studentId }) => picked.has(studentId)),
      () => pick(nobody),
    );
  const groups = [
    { value: everybody, label: m.cnt_all_classes() },
    ...classesOf(pupils).map((name) => ({ value: name, label: name })),
    ...(pupils.some(({ leftSchool }) => leftSchool)
      ? [{ value: whoLeft, label: m.cnt_left() }]
      : []),
  ];
  return (
    <Card>
      <div className="border-b">
        <Toolbar
          inset
          search={search}
          onSearch={setSearch}
          placeholder={m.cnt_find_pupil()}
          filters={
            <Select
              aria-label={m.aff_class()}
              value={group || everybody}
              onValueChange={(next) => setGroup(next === everybody ? "" : next)}
              options={groups}
            />
          }
        />
      </div>
      {found.length === 0 ? (
        <EmptyState title={m.teller_not_found()} />
      ) : (
        <DataList
          columns={columns}
          selected={canRecord ? new Set(picked) : undefined}
          onSelect={canRecord ? pick : undefined}
          rows={found.slice(0, shown).map((pupil) => ({
            key: pupil.studentId,
            onClick: () => onOpen(pupil),
            cells: [
              <span key="name" className="flex min-w-0 flex-col gap-0.5">
                <span className="wrap-anywhere">{pupil.name}</span>
                {pupil.leftSchool ? (
                  <Badge tone="warning" className="self-start">
                    {m.cnt_left()}
                  </Badge>
                ) : (
                  <span className="font-normal text-muted-foreground @xl:hidden">
                    {pupil.className}
                  </span>
                )}
              </span>,
              pupil.className,
              formatRupiah(pupil.spentToday),
              formatRupiah(pupil.balance),
            ],
          }))}
        />
      )}
      {found.length > shown && (
        <CardFooter>
          <Button
            className="pointer-coarse:min-h-11"
            onClick={() => show((before) => before + shownAtOnce)}
          >
            {m.deposit_more()}
          </Button>
        </CardFooter>
      )}
      <BulkBar
        count={picked.size}
        noun={m.cnt_picked()}
        onClear={() => pick(nobody)}
        actions={
          <>
            <Button size="sm" className="pointer-coarse:min-h-11" onClick={() => record("out")}>
              {m.cnt_out()}
            </Button>
            <Button
              size="sm"
              variant="primary"
              className="pointer-coarse:min-h-11"
              onClick={() => record("in")}
            >
              {m.cnt_in()}
            </Button>
          </>
        }
      />
    </Card>
  );
}
