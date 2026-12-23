import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { ActivationPage } from "./features/activation/activation-page";
import { RegionalPage } from "./features/activation/regional-page";
import { ConsoleCredits } from "./features/billing/credits";
import { ConsolePlans } from "./features/billing/plans";
import { RunsPage } from "./features/reconciliation/runs";

import "./app/globals.css";

/**
 * The Cendekia team's internal console: institutions, licenses, invoices and
 * support. A separate app from the school app, so none of its code ships to
 * schools; it gets its own staff sign-in before its first screen with data.
 */
const root = document.getElementById("root");
if (!root) throw new Error("#root not found");

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } })}
    >
      {location.pathname === "/credits" ? (
        <ConsoleCredits />
      ) : location.pathname === "/plans" ? (
        <ConsolePlans />
      ) : location.pathname === "/reconciliation-runs" ? (
        <RunsPage />
      ) : location.pathname === "/regional-checks" ? (
        <RegionalPage />
      ) : (
        <ActivationPage />
      )}
      <footer className="px-4 pb-4 text-xs text-muted-foreground sm:px-6 lg:px-8">
        {m.app_version({ version: import.meta.env.VITE_APP_VERSION })}
      </footer>
    </QueryClientProvider>
  </StrictMode>,
);
