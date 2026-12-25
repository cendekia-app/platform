import type { Incident, ListIncidentsStatus } from "@cendekia/api-client/privacy";
import { formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { useDirectory } from "~/lib/directory";
import { useIncidents } from "~/lib/use-incidents";
import { incidentStates, severities } from "~/lib/words";

import { IncidentForm } from "./components/incident-form";
import { IncidentSheet } from "./components/incident-sheet";

type Filter = "all" | ListIncidentsStatus;
const filters: Filter[] = ["all", "open", "contained", "closed"];

/** Personal-data incidents and the notices the law asks for after each. */
export function IncidentsPage() {
  const [filter, setFilter] = useState<Filter>("all");
  const [open, setOpen] = useState<string>();
  const [adding, setAdding] = useState(false);
  const { nameOf } = useDirectory();
  const pages = useIncidents(filter === "all" ? undefined : filter);
  const picked = pages.items.find((item) => item.id === open);
  return (
    <Page>
      <PageHeader
        title={m.console_incidents()}
        actions={
          <Button variant="primary" onClick={() => setAdding(true)}>
            <PlusIcon aria-hidden />
            {m.console_incident_new()}
          </Button>
        }
      />
      <Block>
        <RecordList<Incident>
          toolbar={
            <Toolbar
              inset
              status={{
                value: filter,
                onChange: setFilter,
                label: m.console_status(),
                options: filters.map((value) => ({
                  value,
                  label: value === "all" ? m.console_all() : incidentStates[value].label(),
                })),
              }}
            />
          }
          pages={pages}
          columns={[
            { label: m.console_summary(), main: true },
            { label: m.console_severity(), width: "w-24", hide: "@xl" },
            { label: m.console_incident_detected(), width: "w-40", hide: "@2xl" },
            { label: m.console_incident_notices(), width: "w-32", hide: "@2xl" },
            { label: m.console_status(), width: "w-28", strong: true },
          ]}
          row={(item) => ({
            key: item.id,
            onClick: () => setOpen(item.id),
            cells: [
              <TwoLine key="summary" title={item.summary} note={nameOf(item.foundationId)} />,
              <Badge key="severity" tone={severities[item.severity].tone}>
                {severities[item.severity].label()}
              </Badge>,
              formatDateTime(new Date(item.detectedAt)),
              m.console_notices_sent({
                sent: formatNumber(item.notices.filter((n) => n.status === "sent").length),
                total: formatNumber(item.notices.length),
              }),
              <Badge key="state" tone={incidentStates[item.status].tone}>
                {incidentStates[item.status].label()}
              </Badge>,
            ],
          })}
          empty={{
            title: filter === "all" ? m.console_incidents_none() : m.console_no_match(),
            description: filter === "all" ? m.console_incidents_none_next() : undefined,
          }}
        />
      </Block>
      {picked && <IncidentSheet incident={picked} onClose={() => setOpen(undefined)} />}
      {adding && <IncidentForm onClose={() => setAdding(false)} />}
    </Page>
  );
}
