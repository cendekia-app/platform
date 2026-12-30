import { getFoundation } from "@cendekia/api-client/org";
import { m } from "@cendekia/i18n/messages";
import { OrgAvatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DetailHeader } from "@cendekia/ui/components/detail-header";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import { Block, Page } from "@cendekia/ui/components/page";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@cendekia/ui/components/tabs";
import { useQuery } from "@tanstack/react-query";
import { useNavigate, useParams, useSearch } from "@tanstack/react-router";
import { useState } from "react";

import { AgreementList } from "~/features/agreements/components/agreement-list";
import { FoundationCredits } from "~/features/billing/foundation-credits";
import { FoundationFees } from "~/features/fee-rules/foundation-fees";
import { Board } from "~/features/foundations/components/board";
import { FoundationForm } from "~/features/foundations/components/name-form";
import { Schools } from "~/features/foundations/components/schools";
import { Summary } from "~/features/foundations/components/summary";
import { foundationTabs, type FoundationTab } from "~/features/foundations/model/tabs";
import { FoundationPrivacy } from "~/features/privacy/foundation-privacy";
import { MonthlyReports } from "~/features/reports/monthly-reports";
import { TicketList } from "~/features/support/components/ticket-list";
import { WeeklyUsage } from "~/features/usage/weekly-usage";
import { consoleError, ok, readOptions } from "~/lib/console-api";

const labels: Record<FoundationTab, () => string> = {
  summary: m.console_overview,
  schools: m.console_unit,
  licence: m.console_agreements,
  credits: m.console_tab_credits,
  fees: m.console_fee_rules,
  usage: m.console_usage_tab,
  reports: m.console_report_tab,
  board: m.console_board,
  privacy: m.nav_privacy,
  support: m.console_support,
};

/** Everything about one customer in one place; the open tab lives in the address, so it can be shared. */
export function FoundationPage() {
  const { foundationId: id } = useParams({ from: "/foundations/$foundationId" });
  const { tab = "summary" } = useSearch({ from: "/foundations/$foundationId" });
  const navigate = useNavigate();
  const [editing, setEditing] = useState(false);
  const foundation = useQuery({
    queryKey: ["foundation", id],
    queryFn: () => ok(getFoundation(id, readOptions)),
  });
  if (!foundation.data)
    return (
      <Page>
        <Card>
          {foundation.error ? (
            <ListError
              message={consoleError(foundation.error)}
              onRetry={() => void foundation.refetch()}
            />
          ) : (
            <ListLoading columns={3} />
          )}
        </Card>
      </Page>
    );
  return (
    <Page>
      <Block>
        <DetailHeader
          visual={<OrgAvatar name={foundation.data.name} size="xl" />}
          title={foundation.data.name}
          actions={<Button onClick={() => setEditing(true)}>{m.console_rename()}</Button>}
        />
      </Block>
      <Block>
        <Tabs
          value={tab}
          onValueChange={(next) =>
            void navigate({
              to: "/foundations/$foundationId",
              params: { foundationId: id },
              search: { tab: next === "summary" ? undefined : (next as FoundationTab) },
              replace: true,
            })
          }
        >
          <TabsList aria-label={foundation.data.name}>
            {foundationTabs.map((value) => (
              <TabsTrigger key={value} value={value}>
                {labels[value]()}
              </TabsTrigger>
            ))}
          </TabsList>
          <TabsContent key={tab} value={tab} className="flex flex-col gap-3">
            {tab === "summary" && <Summary foundation={foundation.data} />}
            {tab === "schools" && <Schools foundation={id} />}
            {tab === "licence" && <AgreementList foundation={id} />}
            {tab === "credits" && <FoundationCredits id={id} />}
            {tab === "fees" && <FoundationFees foundation={id} />}
            {tab === "reports" && <MonthlyReports key={id} foundationId={id} />}
            {tab === "usage" && <WeeklyUsage foundationId={id} />}
            {tab === "board" && <Board foundation={id} />}
            {tab === "privacy" && <FoundationPrivacy foundation={id} />}
            {tab === "support" && <TicketList foundation={id} />}
          </TabsContent>
        </Tabs>
      </Block>
      {editing && <FoundationForm foundation={foundation.data} onClose={() => setEditing(false)} />}
    </Page>
  );
}
