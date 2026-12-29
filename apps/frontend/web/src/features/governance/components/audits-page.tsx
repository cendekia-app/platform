import type { FoundationAudit } from "@cendekia/api-client/consolidation";
import { formatShortDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useQuery } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { governanceQueries } from "../hooks/governance-api";
import { useSteps } from "../hooks/use-steps";
import { auditMark, findingMark, openFindings, waitingFindings } from "../model/audit";
import type { Governed, Reader, Viewer } from "../model/reader";
import { type AuditCan, AuditDialogs, type AuditStep } from "./audit-dialogs";
import { AuditView } from "./audit-view";

/** Internal audits: what waits for the reader first, then every audit; one opens on its own view (spec 0055, UX-001). */
export function AuditsPage({ reader, can }: { reader: Reader; can: AuditCan }) {
  const query = useQuery(governanceQueries.audits(reader));
  const { step, go, close, done } = useSteps<AuditStep>(reader);
  const [opened, open] = useQueryState("audit", parseAsString.withOptions({ history: "push" }));
  const data = query.data;
  const audit = data?.items.find(({ id }) => id === opened);
  const plans = data?.viewer === "office" && can.write;
  return (
    <Page>
      {data && audit ? (
        <AuditView {...{ audit, can, data }} onStep={go} onBack={() => void open(null)} />
      ) : (
        <>
          <PageHeader
            title={m.gov_audits()}
            actions={
              plans && (
                <Button variant="primary" onClick={() => go({ kind: "plan" })}>
                  {m.gov_audit_plan()}
                </Button>
              )
            }
          />
          {data && <Waiting data={data} onOpen={(id) => void open(id)} />}
          <Block>
            <Card>
              <ListState
                query={query}
                explain={errorMessage}
                empty={
                  data?.items.length === 0 && (
                    <EmptyState
                      title={m.gov_audits_none()}
                      description={
                        data.viewer === "office"
                          ? m.gov_audits_none_office()
                          : data.viewer === "school"
                            ? m.gov_audits_none_school()
                            : m.gov_audits_none_board()
                      }
                    />
                  )
                }
              >
                {({ items, viewer, today }) => (
                  <AuditList {...{ items, viewer, today }} onOpen={(id) => void open(id)} />
                )}
              </ListState>
            </Card>
          </Block>
        </>
      )}
      {data && step && "unit" in reader && (
        <AuditDialogs {...{ step, data }} unit={reader.unit} onDone={done} onClose={close} />
      )}
    </Page>
  );
}

function Waiting({
  data: { items, viewer },
  onOpen,
}: {
  data: Governed<FoundationAudit>;
  onOpen: (audit: string) => void;
}) {
  const waiting = waitingFindings(items, viewer);
  if (!waiting.length) return null;
  return (
    <Block>
      <Card>
        <CardHeader title={m.gov_audit_waiting()} />
        <ul className="divide-y px-5 pb-2">
          {waiting.map(({ audit, finding }) => {
            const mark = findingMark(finding, viewer);
            return (
              <li
                key={finding.id}
                className="flex flex-wrap items-center gap-x-4 gap-y-3 py-4 wrap-anywhere"
              >
                <div className="min-w-48 flex-1">
                  <p className="font-medium">{finding.title}</p>
                  <p className="mt-0.5 text-sm text-muted-foreground">
                    {viewer === "school" ? audit.subject : `${audit.schoolName}, ${audit.subject}`}
                  </p>
                  <Badge tone={mark.tone} className="mt-2">
                    {mark.text}
                  </Badge>
                </div>
                <Button className="max-sm:w-full" onClick={() => onOpen(audit.id)}>
                  {m.gov_audit_open()}
                </Button>
              </li>
            );
          })}
        </ul>
      </Card>
    </Block>
  );
}

function AuditList({
  items,
  viewer,
  today,
  onOpen,
}: {
  items: readonly FoundationAudit[];
  viewer: Viewer;
  today: string;
  onOpen: (audit: string) => void;
}) {
  return (
    <DataList
      columns={[
        { label: m.gov_audit_subject(), main: true },
        { label: m.gov_audit_days(), width: "w-56", hide: "@3xl" },
        { label: m.gov_findings_open(), width: "w-32", align: "right", hide: "@2xl" },
        { label: m.gov_state(), width: "w-40" },
      ]}
      rows={items.map((one) => {
        const mark = auditMark(one, today);
        return {
          key: one.id,
          onClick: () => onOpen(one.id),
          cells: [
            <span key="subject" className="min-w-0 wrap-anywhere">
              <span className="block">{one.subject}</span>
              {viewer !== "school" && (
                <span className="block text-sm font-normal text-muted-foreground">
                  {one.schoolName}
                </span>
              )}
            </span>,
            m.gov_span({ from: formatShortDate(one.startsOn), to: formatShortDate(one.endsOn) }),
            m.gov_count_of({ done: openFindings(one).length, of: one.findings.length }),
            <Badge key="state" tone={mark.tone}>
              {mark.text}
            </Badge>,
          ],
        };
      })}
    />
  );
}
