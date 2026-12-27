import type { Intake, OnlineFormRow } from "@cendekia/api-client/admission";
import { formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Tags } from "@cendekia/ui/components/tag";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { onlineApi, onlineKeys } from "../hooks/online-api";
import type { Access } from "../model/intake";
import { formStates, inView, waitingCount, type View } from "../model/online";
import { OnlineSheet } from "./online-sheet";

/** The forms families sent for this wave, the one that waits longest first. */
export function OnlineCard({
  unit,
  wave,
  can,
  onChanged,
  onTaken,
}: {
  unit: string;
  wave: Intake;
  can: Access;
  onChanged: () => void;
  /** A form became this application. */
  onTaken: (application: string) => void;
}) {
  const [opened, open] = useState<string>();
  const [view, setView] = useState<View>("open");
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const query = useQuery({
    queryKey: onlineKeys.forms(unit, wave.id),
    queryFn: () => onlineApi.forms(unit, wave.id),
    gcTime: 0,
  });
  const all = query.data ?? [];
  const waiting = waitingCount(all);
  const columns: DataColumn[] = [
    { label: m.adm_child(), main: true },
    { label: m.online_sent_at(), width: "w-48", hide: "@2xl" },
    ...(wave.documents.length
      ? [{ label: m.online_photos(), width: "w-24", hide: "@xl" as const }]
      : []),
    { label: m.withdrawal_col_status(), width: "w-40", strong: true },
  ];
  const cells = (row: OnlineFormRow) => [
    <span key="name" className="min-w-0">
      <NameCell name={row.erased ? m.adm_erased() : row.name} />
      <Tags items={[row.fromSchool]} />
    </span>,
    formatDateTime(new Date(row.sentAt), { timeZone }),
    ...(wave.documents.length
      ? [m.adm_papers_of({ seen: row.photos.length, total: wave.documents.length })]
      : []),
    <Badge key="state" tone={formStates[row.state].tone}>
      {formStates[row.state].label()}
    </Badge>,
  ];
  const rows = inView(all, view);
  return (
    <Card>
      <CardHeader
        icon={false}
        title={
          waiting ? m.online_title_waiting({ count: formatNumber(waiting) }) : m.online_title()
        }
        actions={
          all.length > 0 && (
            <Segmented
              label={m.online_view()}
              value={view}
              onChange={setView}
              options={[
                { value: "open", label: m.online_view_open() },
                { value: "all", label: m.online_view_all() },
              ]}
            />
          )
        }
      />
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data && !rows.length ? (
            <EmptyState
              title={all.length ? m.online_none_open() : m.online_none()}
              description={all.length ? undefined : m.online_none_hint()}
            />
          ) : undefined
        }
      >
        {() => (
          <DataList
            columns={columns}
            rows={rows.map((row) => ({
              key: row.id,
              cells: cells(row),
              onClick: () => open(row.id),
            }))}
          />
        )}
      </ListState>
      {opened && (
        <OnlineSheet
          unit={unit}
          wave={wave.id}
          id={opened}
          can={can}
          onChanged={onChanged}
          onTaken={(application) => {
            open(undefined);
            onTaken(application);
          }}
          onClose={() => {
            open(undefined);
            onChanged();
          }}
        />
      )}
    </Card>
  );
}
