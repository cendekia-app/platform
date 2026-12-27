import type { Dormitory } from "@cendekia/api-client/boarding";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  BedIcon,
  ClockCountdownIcon,
  PlusIcon,
  SignOutIcon,
  ThermometerIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { boardingApi, keys } from "../hooks/boarding-api";
import { bedCounts, type FreeRoom, type Sleeper, sleepersOf } from "../model/beds";
import { AddResidentSheet } from "./add-resident-sheet";
import { DormitoryCard } from "./dormitory-card";
import { DormitorySheet } from "./dormitory-sheet";
import { ResidentSheet } from "./resident-sheet";

/** The office manages dormitories and fills beds; a caretaker moves the residents they look after. */
export type DormitoryAccess = { manage: boolean; move: boolean };

/** Who sleeps where, and who is outside, late or resting now (0063 FR-004). */
export function DormitoriesPage({ unit, can }: { unit: string | null; can: DormitoryAccess }) {
  return unit ? (
    <Dormitories key={unit} unit={unit} can={can} />
  ) : (
    <PickUnit title={m.nav_dormitories()} />
  );
}

type Asked =
  | { sheet: "dormitory"; dormitory?: Dormitory }
  | { sheet: "add"; place: FreeRoom }
  | { sheet: "resident"; resident: Sleeper };

function Dormitories({ unit, can }: { unit: string; can: DormitoryAccess }) {
  const client = useQueryClient();
  const [asked, ask] = useState<Asked>();
  const query = useQuery({
    queryKey: keys.dormitories(unit),
    queryFn: () => boardingApi.dormitories(unit),
  });
  const items = query.data?.items ?? [];
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
    close();
  };
  const add = can.manage && (
    <Button
      variant="primary"
      className="pointer-coarse:min-h-11"
      onClick={() => ask({ sheet: "dormitory" })}
    >
      <PlusIcon aria-hidden />
      {m.dorm_new()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_dormitories()} actions={items.length > 0 && add} />
      {items.length > 0 ? (
        <>
          <Counts dormitories={items} />
          {items.map((dormitory) => (
            <Block key={dormitory.id}>
              <DormitoryCard
                dormitory={dormitory}
                onChange={can.manage ? () => ask({ sheet: "dormitory", dormitory }) : undefined}
                onAdd={can.manage ? (place) => ask({ sheet: "add", place }) : undefined}
                onOpen={(resident) => ask({ sheet: "resident", resident })}
              />
            </Block>
          ))}
        </>
      ) : (
        <Block>
          <Card>
            <ListState
              query={query}
              explain={errorMessage}
              empty={query.data && <NoDormitories can={can} action={add || undefined} />}
            >
              {() => null}
            </ListState>
          </Card>
        </Block>
      )}
      <Sheets
        unit={unit}
        asked={asked}
        dormitories={items}
        today={query.data?.today}
        canMove={can.move}
        onSaved={settle}
        onClose={close}
      />
    </Page>
  );
}

/** The sheet asked for, over the dormitories. */
function Sheets({
  unit,
  asked,
  dormitories,
  today,
  canMove,
  onSaved,
  onClose,
}: {
  unit: string;
  asked: Asked | undefined;
  dormitories: readonly Dormitory[];
  today: string | undefined;
  canMove: boolean;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  return (
    <>
      {asked?.sheet === "dormitory" && (
        <DormitorySheet
          unit={unit}
          dormitory={asked.dormitory}
          onSaved={onSaved}
          onClose={onClose}
        />
      )}
      {asked?.sheet === "add" && today && (
        <AddResidentSheet
          unit={unit}
          place={asked.place}
          today={today}
          taken={sleepersOf(dormitories).map(({ studentId }) => studentId)}
          onSaved={onSaved}
          onClose={onClose}
        />
      )}
      {asked?.sheet === "resident" && (
        <ResidentSheet
          unit={unit}
          resident={asked.resident}
          dormitories={dormitories}
          canMove={canMove}
          onSaved={onSaved}
          onClose={onClose}
        />
      )}
    </>
  );
}

function NoDormitories({ can, action }: { can: DormitoryAccess; action: ReactNode }) {
  if (can.move && !can.manage)
    return <EmptyState title={m.dorm_mine_none()} description={m.dorm_mine_none_hint()} />;
  return (
    <EmptyState
      title={m.dorm_none()}
      description={can.manage ? m.dorm_none_hint() : undefined}
      action={action}
    />
  );
}

function Counts({ dormitories }: { dormitories: readonly Dormitory[] }) {
  const counts = bedCounts(dormitories);
  return (
    <Block>
      <FigureStrip
        items={[
          {
            label: m.dorm_residents(),
            value: formatNumber(counts.residents),
            of: m.dorm_filled({
              taken: formatNumber(counts.residents),
              beds: formatNumber(counts.beds),
            }),
            icon: <BedIcon />,
          },
          { label: m.dorm_outside(), value: formatNumber(counts.outside), icon: <SignOutIcon /> },
          {
            label: m.dorm_late(),
            value: formatNumber(counts.late),
            warn: counts.late > 0,
            icon: <ClockCountdownIcon />,
          },
          {
            label: m.dorm_resting(),
            value: formatNumber(counts.resting),
            icon: <ThermometerIcon />,
          },
        ]}
      />
    </Block>
  );
}
