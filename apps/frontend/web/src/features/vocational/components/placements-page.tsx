import type { VocationalPlacement } from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { BriefcaseIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, parseAsStringLiteral, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { periodText } from "~/lib/vocational";

import { keys, vocationalApi } from "../hooks/vocational-api";
import {
  needsOf,
  type PlacementView,
  placementsIn,
  placementStanding,
  placementViews,
} from "../model/standing";
import { PlaceSheet } from "./place-sheet";
import { type PlacementAccess, PlacementPage } from "./placement-page";

type Access = PlacementAccess;

/** The internships of the unit, or those a teacher supervises. `murid` is the open one (0066 UX-001). */
export function PlacementsPage({ unit, can }: { unit: string | null; can: Access }) {
  const [placement, open] = useQueryState("murid", parseAsString.withOptions({ history: "push" }));
  if (!unit) return <PickUnit title={m.nav_vocational_placements()} />;
  if (placement)
    return (
      <PlacementPage
        key={placement}
        {...{ unit, can, id: placement }}
        onBack={() => void open(null)}
      />
    );
  return <Placements key={unit} {...{ unit, can }} onOpen={(id) => void open(id)} />;
}

const viewNames: Record<PlacementView, () => string> = {
  perlu: m.voc_view_needs,
  berjalan: m.voc_view_running,
  semua: m.voc_view_all,
};

type ListProps = { unit: string; can: Access; onOpen: (id: string) => void };

function Placements({ unit, can, onOpen }: ListProps) {
  const client = useQueryClient();
  const [placing, place] = useState(false);
  const query = useQuery({
    queryKey: keys.placements(unit),
    queryFn: () => vocationalApi.placements(unit),
    gcTime: 0,
  });
  const empty = query.data?.items.length === 0;
  const add = can.place && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => place(true)}>
      <PlusIcon aria-hidden />
      {m.voc_place()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.voc_internships()} actions={!empty && add} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<BriefcaseIcon />}
                  title={m.voc_placements_none()}
                  description={
                    can.place
                      ? m.voc_placements_none_hint()
                      : can.supervise
                        ? m.voc_placements_none_mine()
                        : undefined
                  }
                  action={add || undefined}
                />
              ) : undefined
            }
          >
            {({ items, today }) => <Found {...{ items, today, onOpen }} />}
          </ListState>
        </Card>
      </Block>
      {placing && query.data && (
        <PlaceSheet
          unit={unit}
          today={query.data.today}
          onSaved={() => {
            void client.invalidateQueries({ queryKey: keys.all(unit) });
            toast.success(m.voc_placed());
            place(false);
          }}
          onClose={() => place(false)}
        />
      )}
    </Page>
  );
}

const columns: DataColumn[] = [
  { label: m.thf_pupil(), main: true },
  { label: m.voc_period(), width: "w-52", hide: "@2xl" },
  { label: m.voc_supervisor(), width: "w-40", hide: "@3xl" },
  { label: m.lvo_status(), width: "w-36", align: "right", strong: true },
];
const step = 50;

function Found({
  items,
  today,
  onOpen,
}: {
  items: readonly VocationalPlacement[];
  today: string;
  onOpen: (id: string) => void;
}) {
  const needing = items.filter((placement) => needsOf(placement).length > 0).length;
  const [asked, ask] = useQueryState("tampilan", parseAsStringLiteral(placementViews));
  const [search, type] = useState("");
  const [shown, show] = useState(step);
  const view = asked ?? (needing > 0 ? "perlu" : "berjalan");
  const found = placementsIn(items, view, search);
  return (
    <>
      <Toolbar
        inset
        search={search}
        onSearch={type}
        placeholder={m.voc_placements_search()}
        status={{
          value: view,
          onChange: (next) => {
            void ask(next);
            show(step);
          },
          label: m.voc_views(),
          options: placementViews.map((value) => ({
            value,
            label: viewNames[value](),
            count: value === "perlu" ? needing : undefined,
          })),
        }}
      />
      {found.length === 0 ? (
        <EmptyState
          title={
            search.trim()
              ? m.search_select_none()
              : view === "perlu"
                ? m.voc_needs_none()
                : m.voc_view_none()
          }
        />
      ) : (
        <DataList
          columns={columns}
          rows={found.slice(0, shown).map((placement) => {
            const { name, tone } = placementStanding(placement, today);
            return {
              key: placement.id,
              onClick: () => onOpen(placement.id),
              cells: [
                <span key="name" className="flex min-w-0 flex-col gap-0.5">
                  {placement.name}
                  <span className="font-normal text-muted-foreground">{placement.partner}</span>
                </span>,
                periodText(placement),
                placement.supervisor,
                <Badge key="standing" tone={tone}>
                  {name()}
                </Badge>,
              ],
            };
          })}
        />
      )}
      {found.length > shown && (
        <div className="px-4 pb-4">
          <Button className="pointer-coarse:min-h-11" onClick={() => show(shown + step)}>
            {m.deposit_more()}
          </Button>
        </div>
      )}
    </>
  );
}
