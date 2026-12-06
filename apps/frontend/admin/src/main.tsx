import { m } from "@cendekia/i18n/messages";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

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
    <main className="mx-auto max-w-5xl p-8">
      <h1 className="text-xl font-semibold">{m.console_title()}</h1>
    </main>
  </StrictMode>,
);
