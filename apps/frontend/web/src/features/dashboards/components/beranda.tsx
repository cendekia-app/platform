import { m } from "@cendekia/i18n/messages";
import { buttonVariants } from "@cendekia/ui/components/button";
import { Page } from "@cendekia/ui/components/page";
import { CheckBadgeIcon } from "@heroicons/react/20/solid";
import { BuildingOffice2Icon } from "@heroicons/react/24/outline";
import type { ReactNode } from "react";

import { RouteLink } from "~/components/dashboard/route-link";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import type { PagePath } from "~/lib/page-path";

import { useFoundationOverview, useSchoolOverview } from "../hooks/use-overview";
import type { FoundationOverview } from "../model/dashboard-repository";
import { foundationTable } from "../model/overview-figures";
import { SCHOOL_BLOCKS, type IsOn } from "../model/school-blocks";
import { DashboardHeader } from "./dashboard-header";
import { FoundationDashboard, INSTITUTIONS_ROUTE } from "./foundation-dashboard";
import { OverviewState } from "./overview-state";
import { PrincipalDashboard } from "./principal-dashboard";

export function ApprovalsLink({ route }: { route: PagePath }) {
  return (
    <RouteLink route={route} className={buttonVariants({ variant: "primary" })}>
      <CheckBadgeIcon />
      {m.nav_approvals()}
    </RouteLink>
  );
}

/** The Ringkasan for the unit in view; show the approvals shortcut only if its page is listed. */
export function SchoolHome({
  person,
  isOn,
  approvalsRoute,
  children,
}: {
  person: string | null;
  isOn: IsOn;
  approvalsRoute: PagePath | null;
  /** What needs attention today, between the greeting and the figures. */
  children?: ReactNode;
}) {
  const overview = useSchoolOverview();
  return (
    <Page>
      <DashboardHeader person={person} showAttendancePeriod={isOn(SCHOOL_BLOCKS.attendance)}>
        {approvalsRoute && <ApprovalsLink route={approvalsRoute} />}
      </DashboardHeader>
      {children}
      <OverviewState query={overview}>
        {(data) => <PrincipalDashboard overview={data} isOn={isOn} />}
      </OverviewState>
    </Page>
  );
}

const summaryHeader = () => [
  m.dashboard_col_institution(),
  m.dashboard_students(),
  m.dashboard_savings_held(),
  m.dashboard_billing_paid(),
  m.dashboard_report_cards_ready(),
  m.dashboard_receivables_60(),
];

function FoundationExport({ overview }: { overview: FoundationOverview }) {
  return (
    <ExportMenu
      kind="document"
      subject={m.dashboard_export_subject()}
      label={m.dashboard_download()}
      table={() => foundationTable(overview, summaryHeader())}
    />
  );
}

/** The foundation's Ringkasan, at the foundation tier. */
export function FoundationHome({ person }: { person: string | null }) {
  const overview = useFoundationOverview();
  return (
    <Page>
      <DashboardHeader person={person}>
        {overview.data && <FoundationExport overview={overview.data} />}
        <RouteLink route={INSTITUTIONS_ROUTE} className={buttonVariants({ variant: "primary" })}>
          <BuildingOffice2Icon />
          {m.dashboard_institutions_title()}
        </RouteLink>
      </DashboardHeader>
      <OverviewState query={overview}>
        {(data) => <FoundationDashboard overview={data} />}
      </OverviewState>
    </Page>
  );
}
