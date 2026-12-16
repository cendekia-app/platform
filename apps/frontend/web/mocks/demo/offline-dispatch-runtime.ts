export type DemoDispatchRuntime = {
  id: string;
  mayRetire: () => boolean;
  subscribe?: (listener: () => void) => () => void;
};

/** One synthetic ledger owner per top-level document, installed before asynchronous demo startup. */
export function getDemoDispatchRuntime(
  hostWindow: Window = window,
): DemoDispatchRuntime | undefined {
  if (hostWindow !== hostWindow.top) return undefined; // Same-origin frames can share this tab's storage.
  const documentRun = Symbol.for("cendekia.demo-deposit.document-run");
  const host = hostWindow as Window & { [documentRun]?: DemoDispatchRuntime };
  const current = host[documentRun];
  if (current) return current;

  const navigation = host.performance.getEntriesByType?.("navigation")[0] as
    | PerformanceNavigationTiming
    | undefined;
  let shownAfterReload = false;
  let revoked = false;
  const listeners = new Set<() => void>();
  const mayRetire = () => shownAfterReload && !revoked;
  const runtime: DemoDispatchRuntime = {
    id: crypto.randomUUID(),
    mayRetire,
    subscribe(listener) {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
  };
  const update = (change: () => void) => {
    const previous = mayRetire();
    change();
    if (mayRetire() !== previous) for (const listener of listeners) listener();
  };
  host.addEventListener(
    "pagehide",
    () =>
      update(() => {
        revoked = true;
      }),
    { once: true },
  );
  host.addEventListener("pageshow", (event) =>
    update(() => {
      if (event.persisted) revoked = true;
      else shownAfterReload = navigation?.type === "reload";
    }),
  );
  host[documentRun] = runtime;
  return runtime;
}
