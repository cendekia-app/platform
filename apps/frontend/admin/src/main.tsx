import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { ActivationPage } from "./features/activation/activation-page";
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
    {window.location.pathname === "/reconciliation-runs" ? (
      <QueryClientProvider client={new QueryClient()}>
        <RunsPage />
      </QueryClientProvider>
    ) : (
      <ActivationPage />
    )}
  </StrictMode>,
);
