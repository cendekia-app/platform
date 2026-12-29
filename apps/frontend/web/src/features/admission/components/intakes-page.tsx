import type { Intake } from "@cendekia/api-client/admission";
import { formatDate, formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { Tag } from "@cendekia/ui/components/tag";
import { CalendarDotsIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { admissionApi, keys } from "../hooks/admission-api";
import { waveName, waveState, type Access } from "../model/intake";
import { IntakeSheet } from "./intake-sheet";
import { PortalCard } from "./page-card";
import { WavePage } from "./wave-page";

/** The intake at the front office (spec 0024): the waves of the school, then one wave at a time. */
export function IntakesPage({ unit, can }: { unit: string | null; can: Access }) {
  const [openId, open] = useQueryState("gelombang", parseAsString.withOptions({ history: "push" }));
  if (!unit)
    return (
      <Page>
        <PageHeader title={m.nav_intakes()} />
        <Block>
          <PageMessage>{m.adm_pick_unit()}</PageMessage>
        </Block>
      </Page>
    );
  if (openId)
    return <WavePage key={openId} unit={unit} id={openId} can={can} back={() => void open(null)} />;
  return <Waves unit={unit} can={can} onOpen={(id) => void open(id)} />;
}

const columns: DataColumn[] = [
  { label: m.adm_wave(), main: true },
  { label: m.adm_days(), width: "w-56", hide: "@2xl" },
  { label: m.adm_seats_taken(), width: "w-40", hide: "@xl" },
  { label: m.withdrawal_col_status(), width: "w-36", strong: true },
];

function Waves({ unit, can, onOpen }: { unit: string; can: Access; onOpen: (id: string) => void }) {
  const client = useQueryClient();
  const waves = useQuery({ queryKey: keys.waves(unit), queryFn: () => admissionApi.waves(unit) });
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const today = useState(() => new Date())[0];
  const [preparing, prepare] = useState(false);
  const action = can.prepare && waves.data && (
    <Button variant="primary" onClick={() => prepare(true)}>
      <PlusIcon aria-hidden />
      {m.adm_prepare()}
    </Button>
  );
  const none = waves.data?.length === 0;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_intakes()}
        actions={!none && action && <span className="contents max-sm:hidden">{action}</span>}
      />
      {can.online && (
        <Block>
          <PortalCard unit={unit} canChange={can.page} />
        </Block>
      )}
      <Block>
        <Card>
          <ListState
            query={waves}
            explain={errorMessage}
            empty={
              none ? (
                <EmptyState
                  icon={<CalendarDotsIcon />}
                  title={m.adm_empty()}
                  description={can.prepare ? m.adm_empty_hint() : m.adm_empty_wait()}
                  action={action || undefined}
                />
              ) : undefined
            }
          >
            {(rows) => (
              <DataList
                columns={columns}
                rows={rows.map((wave) => ({
                  key: wave.id,
                  cells: cells(wave, formatIsoDate(today, { timeZone })),
                  onClick: () => onOpen(wave.id),
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {!none && action && <ActionDock>{action}</ActionDock>}
      {preparing && (
        <IntakeSheet
          unit={unit}
          central={can.central}
          onSaved={(wave) => {
            prepare(false);
            toast.success(m.adm_prepared());
            client.setQueryData(keys.wave(unit, wave.id), wave);
            void client.invalidateQueries({ queryKey: keys.waves(unit) });
            onOpen(wave.id);
          }}
          onClose={() => prepare(false)}
        />
      )}
    </Page>
  );
}

function cells(wave: Intake, today: string) {
  const state = waveState(wave, today);
  const taken = wave.seats - wave.freeSeats;
  return [
    <span key="name" className="min-w-0">
      <span className="block truncate">{waveName(wave)}</span>
      <span className="mt-0.5 flex flex-wrap gap-1">
        <Tag>{wave.gradeLevelName}</Tag>
        <Tag>{wave.schoolYearName}</Tag>
        {wave.ownPupils && <Tag>{m.onward_own()}</Tag>}
      </span>
    </span>,
    m.adm_range({ from: formatDate(wave.opensOn), to: formatDate(wave.endsOn) }),
    <span key="seats" className="flex w-full max-w-36 flex-col gap-1.5">
      <span>{m.adm_seats_of({ taken: formatNumber(taken), seats: formatNumber(wave.seats) })}</span>
      <Progress aria-label={m.adm_seats_taken()} value={taken} max={wave.seats} />
    </span>,
    <Badge key="state" tone={state.tone}>
      {state.label()}
    </Badge>,
  ];
}
