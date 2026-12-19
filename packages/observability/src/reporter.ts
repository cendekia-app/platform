import { redact, stripQuery } from "./redact";

/** One error, ready to send: redacted, with where and in which build it happened. */
export interface ErrorReport {
  name: string;
  message: string;
  stack?: string;
  /** Page path only; the query string can carry identifiers and is dropped. */
  path?: string;
  context: Record<string, unknown>;
  release: string;
  env: string;
  time: string;
}

/** Sends a report somewhere: the console by default, Grafana Faro in deployed builds. */
export type Transport = (report: ErrorReport) => void;

export interface Reporter {
  /** Reports an error with optional context; sensitive context keys are redacted. */
  capture(error: unknown, context?: Record<string, unknown>): void;
  /** Reports uncaught errors and unhandled rejections from target; returns an uninstall function. */
  install(target?: Pick<Window, "addEventListener" | "removeEventListener">): () => void;
}

export interface ReporterOptions {
  release: string;
  env: string;
  transport?: Transport;
  now?: () => Date;
  path?: () => string | undefined;
}

const consoleTransport: Transport = (report) => console.error("[cendekia]", report);

/** Creates the app's error reporter. Create one per app, at startup. */
export function createReporter({
  release,
  env,
  transport = consoleTransport,
  now = () => new Date(),
  path = () => globalThis.location?.pathname,
}: ReporterOptions): Reporter {
  const capture: Reporter["capture"] = (error, context = {}) => {
    const err = error instanceof Error ? error : new Error(String(error));
    const p = path();
    transport({
      name: stripQuery(err.name),
      message: stripQuery(err.message),
      ...(err.stack ? { stack: stripQuery(err.stack) } : {}),
      ...(p ? { path: stripQuery(p) } : {}),
      context: redact(context) as Record<string, unknown>,
      release,
      env,
      time: now().toISOString(),
    });
  };

  const onError = (e: ErrorEvent) => capture(e.error ?? e.message, { source: "window.onerror" });
  const onRejection = (e: PromiseRejectionEvent) =>
    capture(e.reason, { source: "unhandledrejection" });

  return {
    capture,
    install(target = globalThis) {
      target.addEventListener("error", onError);
      target.addEventListener("unhandledrejection", onRejection);
      return () => {
        target.removeEventListener("error", onError);
        target.removeEventListener("unhandledrejection", onRejection);
      };
    },
  };
}
