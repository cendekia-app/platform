import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import {
  createRootRoute,
  createRoute,
  createRouter,
  lazyRouteComponent,
  Link,
} from "@tanstack/react-router";

import { foundationTabs, type FoundationTab } from "~/features/foundations/model/tabs";

import { ConsoleShell } from "./shell/console-shell";

function NotFound() {
  return (
    <Card>
      <EmptyState
        title={m.console_page_missing()}
        action={
          <Button asChild>
            <Link to="/">{m.console_overview()}</Link>
          </Button>
        }
      />
    </Card>
  );
}

const root = createRootRoute({ component: ConsoleShell, notFoundComponent: NotFound });
const page = <P extends string>(path: P) => ({ getParentRoute: () => root, path });

const routeTree = root.addChildren([
  createRoute({
    ...page("/"),
    component: lazyRouteComponent(
      () => import("~/features/overview/overview-page"),
      "OverviewPage",
    ),
  }),
  createRoute({
    ...page("/foundations"),
    component: lazyRouteComponent(
      () => import("~/features/foundations/foundations-page"),
      "FoundationsPage",
    ),
  }),
  createRoute({
    ...page("/foundations/$foundationId"),
    validateSearch: (search): { tab?: FoundationTab } => ({
      tab: foundationTabs.find((tab) => tab === search.tab),
    }),
    component: lazyRouteComponent(() => import("./pages/foundation-page"), "FoundationPage"),
  }),
  createRoute({
    ...page("/sign-ups"),
    component: lazyRouteComponent(() => import("./pages/sign-ups-page"), "SignUpsPage"),
  }),
  createRoute({
    ...page("/agreements"),
    component: lazyRouteComponent(
      () => import("~/features/agreements/agreements-page"),
      "AgreementsPage",
    ),
  }),
  createRoute({
    ...page("/support"),
    component: lazyRouteComponent(() => import("~/features/support/support-page"), "SupportPage"),
  }),
  createRoute({
    ...page("/plans"),
    component: lazyRouteComponent(() => import("~/features/billing/plans"), "ConsolePlans"),
  }),
  createRoute({
    ...page("/invoices"),
    component: lazyRouteComponent(() => import("~/features/billing/invoices"), "ConsoleInvoices"),
  }),
  createRoute({
    ...page("/credits"),
    component: lazyRouteComponent(() => import("~/features/billing/credits"), "ConsoleCredits"),
  }),
  createRoute({
    ...page("/activation"),
    component: lazyRouteComponent(
      () => import("~/features/activation/activation-page"),
      "ActivationPage",
    ),
  }),
  createRoute({
    ...page("/regional-checks"),
    component: lazyRouteComponent(
      () => import("~/features/activation/regional-page"),
      "RegionalPage",
    ),
  }),
  createRoute({
    ...page("/reconciliation-runs"),
    component: lazyRouteComponent(() => import("~/features/reconciliation/runs"), "RunsPage"),
  }),
  createRoute({
    ...page("/incidents"),
    component: lazyRouteComponent(
      () => import("~/features/incidents/incidents-page"),
      "IncidentsPage",
    ),
  }),
  createRoute({
    ...page("/features"),
    component: lazyRouteComponent(() => import("~/features/flags/flags-page"), "FlagsPage"),
  }),
  createRoute({
    ...page("/audit"),
    component: lazyRouteComponent(() => import("~/features/audit/audit-page"), "AuditPage"),
  }),
]);

export const router = createRouter({
  routeTree,
  defaultPreload: "intent",
  defaultErrorComponent: ({ reset }) => <ErrorState onRetry={reset} />,
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
