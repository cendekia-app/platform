import type { FoundationWave } from "@cendekia/api-client/admission";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { Tags } from "@cendekia/ui/components/tag";
import { ArmchairIcon, HouseLineIcon, UserCheckIcon, UsersThreeIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import type { ExportTable } from "~/lib/spreadsheet";

import { centralApi, centralKeys } from "../hooks/central-api";
import { applicants, type SchoolWave, schoolWaves, seatsHeld, totals } from "../model/central";
import { waveState } from "../model/intake";

const none = "–";
const stateOn = (wave: FoundationWave, today: string) =>
  waveState({ ...wave, takesApplicants: wave.opensOn <= today && today <= wave.endsOn }, today);

/** The board sees which school fills up while there is still time to act (spec 0057 FR-008). Numbers only, no names. */
export function FoundationAdmissions({ foundation }: { foundation: string }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const query = useQuery({
    queryKey: centralKeys.overview(foundation),
    queryFn: () => centralApi.overview(foundation),
  });
  const rows = schoolWaves(query.data ?? []);
  const sum = totals(rows);
  return (
    <Page>
      <PageHeader
        title={m.central_title()}
        actions={
          rows.length > 0 && (
            <ExportMenu subject={m.central_export()} table={() => exportOf(rows, today)} />
          )
        }
      >
        <p className="text-sm text-muted-foreground">{m.central_hint()}</p>
      </PageHeader>
      {sum.seats > 0 && (
        <Block>
          <FigureStrip
            items={[
              {
                label: m.adm_seats_taken(),
                value: formatNumber(sum.held),
                of: m.adm_of_seats({ seats: formatNumber(sum.seats) }),
                meter: Math.round((sum.held / sum.seats) * 100),
                icon: <ArmchairIcon />,
              },
              {
                label: m.central_applicants(),
                value: formatNumber(sum.applicants),
                icon: <UsersThreeIcon />,
              },
              {
                label: m.adm_state_enrolled(),
                value: formatNumber(sum.enrolled),
                icon: <UserCheckIcon />,
              },
              {
                label: m.central_from_foundation(),
                value: formatNumber(sum.fromFoundation),
                icon: <HouseLineIcon />,
              },
            ]}
          />
        </Block>
      )}
      <Block>
        <Card>
          <CardHeader icon={false} title={m.central_waves()} />
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.length === 0 && (
                <EmptyState title={m.central_none()} description={m.central_none_hint()} />
              )
            }
          >
            {() => (
              <DataList
                columns={[
                  { label: m.central_school(), main: true },
                  { label: m.adm_seats_taken(), width: "w-28", strong: true },
                  { label: m.central_applicants(), width: "w-24", align: "right" },
                  { label: m.central_waiting(), width: "w-32", align: "right", hide: "@2xl" },
                  {
                    label: m.central_from_foundation(),
                    width: "w-32",
                    align: "right",
                    hide: "@2xl",
                  },
                  { label: m.adm_state_enrolled(), width: "w-24", align: "right", hide: "@xl" },
                  { label: m.withdrawal_col_status(), width: "w-36", hide: "@3xl" },
                ]}
                rows={rows.map((row) => ({
                  key: row.wave?.id ?? row.unitId,
                  cells: cells(row, today),
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

function cells({ school, wave }: SchoolWave, today: string) {
  const name = (
    <span key="name" className="min-w-0">
      <span className="block font-medium wrap-anywhere">{school}</span>
      <Tags
        items={
          wave
            ? [wave.name, wave.gradeLevel, wave.schoolYear, wave.ownPupils && m.onward_own()]
            : [m.adm_empty()]
        }
      />
    </span>
  );
  if (!wave) return [name, none, none, none, none, none, none];
  const held = seatsHeld(wave.counts);
  const state = stateOn(wave, today);
  return [
    name,
    <span key="seats" className="flex w-full max-w-36 flex-col gap-1.5">
      <span>{m.adm_seats_of({ taken: formatNumber(held), seats: formatNumber(wave.seats) })}</span>
      <Progress aria-label={m.adm_seats_taken()} value={held} max={wave.seats} />
    </span>,
    formatNumber(applicants(wave.counts)),
    formatNumber(wave.waitingOnline),
    formatNumber(wave.fromFoundation),
    formatNumber(wave.counts.enrolled),
    <Badge key="state" tone={state.tone}>
      {state.label()}
    </Badge>,
  ];
}

const exportOf = (rows: readonly SchoolWave[], today: string): ExportTable => ({
  header: [
    m.central_school(),
    m.adm_wave(),
    m.adm_grade(),
    m.adm_year(),
    m.adm_seats(),
    m.adm_seats_taken(),
    m.central_applicants(),
    m.central_waiting(),
    m.central_from_foundation(),
    m.adm_state_enrolled(),
    m.withdrawal_col_status(),
  ],
  rows: rows.map(({ school, wave }) =>
    wave
      ? [
          school,
          wave.name,
          wave.gradeLevel,
          wave.schoolYear,
          wave.seats,
          seatsHeld(wave.counts),
          applicants(wave.counts),
          wave.waitingOnline,
          wave.fromFoundation,
          wave.counts.enrolled,
          stateOn(wave, today).label(),
        ]
      : [school, "", "", "", "", "", "", "", "", "", m.adm_empty()],
  ),
});
