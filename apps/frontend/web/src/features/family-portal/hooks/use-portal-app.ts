import { useEffect, useState } from "react";

import { env } from "~/lib/env";

import { installOf } from "../model/install";

/** Chrome's own event; TypeScript's DOM types do not know it. */
type InstallPrompt = Event & {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
};

const closedKey = "cendekia-portal-install-closed";
/** A browser that refuses storage shows the offer again, which costs nothing. */
const wasClosed = () => {
  try {
    return localStorage.getItem(closedKey) !== null;
  } catch {
    return false;
  }
};
const rememberClosed = () => {
  try {
    localStorage.setItem(closedKey, "1");
  } catch {
    // See wasClosed.
  }
};

const links = [
  { rel: "manifest", href: "/portal.webmanifest" },
  { rel: "apple-touch-icon", href: "/icons/portal-apple-180.png" },
];

/** Makes the pages of the portal, and only those, an app of their own (spec 0036 FR-015). */
export function usePortalApp() {
  const [prompt, setPrompt] = useState<InstallPrompt>();
  const [closed, setClosed] = useState(wasClosed);
  const [installed, setInstalled] = useState(
    () => window.matchMedia("(display-mode: standalone)").matches,
  );
  useEffect(() => {
    const keep = (event: Event) => {
      event.preventDefault();
      setPrompt(event as InstallPrompt);
    };
    const done = () => setInstalled(true);
    window.addEventListener("beforeinstallprompt", keep);
    window.addEventListener("appinstalled", done);
    const added = links.map((link) => Object.assign(document.createElement("link"), link));
    document.head.append(...added);
    // Without the worker the portal still works; it only loses its offline page.
    if (!env.VITE_API_MOCK)
      void navigator.serviceWorker
        ?.register("/portal-worker.js", { scope: "/my-children" })
        .catch(() => undefined);
    return () => {
      window.removeEventListener("beforeinstallprompt", keep);
      window.removeEventListener("appinstalled", done);
      for (const link of added) link.remove();
    };
  }, []);
  const close = () => {
    rememberClosed();
    setClosed(true);
  };
  return {
    offer: installOf({ installed, closed, ready: !!prompt, userAgent: navigator.userAgent }),
    close,
    /** The browser asks once per event, so a refusal closes the offer. */
    install: async () => {
      if (!prompt) return;
      await prompt.prompt();
      const { outcome } = await prompt.userChoice;
      setPrompt(undefined);
      if (outcome === "dismissed") close();
    },
  };
}
