import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ArrowDownTrayIcon } from "@heroicons/react/20/solid";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { PageMessage } from "~/components/states/page-message";

import { people } from "../hooks/audit-api";
import type { PolicyWords } from "../model/describe";
import { noFilter } from "../model/filter";
import { AuditToolbar, type View } from "./audit-toolbar";
import { ChainLine } from "./chain-line";
import { ChangesList } from "./changes-list";
import { ExportDialog } from "./export-dialog";
import { ReadsList } from "./reads-list";

type Access = { read: boolean; reads: boolean; export: boolean; people: boolean; grants: boolean };

/** Who changed what in the school, who opened personal data, and whether that record is still intact. */
export function AuditPage({
  unit,
  can,
  policy,
}: {
  unit: string | null;
  can: Access;
  policy: PolicyWords;
}) {
  const [exporting, setExporting] = useState(false);
  const allowed = unit !== null && can.read;
  return (
    <Page>
      <PageHeader
        title={m.audit_title()}
        actions={
          allowed &&
          can.export && (
            <Button onClick={() => setExporting(true)}>
              <ArrowDownTrayIcon aria-hidden />
              {m.audit_export()}
            </Button>
          )
        }
      />
      <Block className="grid gap-3">
        {allowed ? (
          <>
            <ChainLine unit={unit} />
            <Log key={unit} unit={unit} can={can} policy={policy} />
            {exporting && <ExportDialog unit={unit} onClose={() => setExporting(false)} />}
          </>
        ) : (
          <PageMessage>{unit ? m.pupil_denied() : m.pupil_choose()}</PageMessage>
        )}
      </Block>
    </Page>
  );
}

function Log({ unit, can, policy }: { unit: string; can: Access; policy: PolicyWords }) {
  const [view, setView] = useState<View>("changes");
  const [filter, setFilter] = useState(noFilter);
  const names = useQuery({
    queryKey: ["audit-people", unit],
    queryFn: () => people(unit),
    enabled: can.people,
    gcTime: 0,
  });
  const list = { unit, filter, people: names.data ?? [] };
  return (
    <Card>
      <AuditToolbar
        view={view}
        onView={can.reads ? setView : undefined}
        filter={filter}
        onFilter={setFilter}
        people={list.people}
      />
      {/* A new filter starts at the newest page again. */}
      {view === "changes" ? (
        <ChangesList
          key={JSON.stringify(filter)}
          {...list}
          policy={policy}
          onRecord={(record) => setFilter({ ...noFilter, record })}
        />
      ) : (
        <ReadsList key={JSON.stringify(filter)} {...list} canSeeGrants={can.grants} />
      )}
    </Card>
  );
}
