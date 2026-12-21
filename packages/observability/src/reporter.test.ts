import { describe, expect, it } from "vitest";

import { createReporter, type ErrorReport } from "./reporter";

const setup = () => {
  const sent: ErrorReport[] = [];
  const reporter = createReporter({
    release: "v0.1.0",
    env: "staging",
    transport: (r) => sent.push(r),
    now: () => new Date("2026-12-04T07:00:00Z"),
    path: () => "/finance/savings",
  });
  return { sent, reporter };
};

describe("createReporter", () => {
  it("sends a redacted report with release and path", () => {
    const { sent, reporter } = setup();
    reporter.capture(new TypeError("boom"), { nik: "3209", unit: "u1" });
    expect(sent).toHaveLength(1);
    expect(sent[0]).toMatchObject({
      name: "TypeError",
      message: "boom",
      path: "/finance/savings",
      context: { nik: "[redacted]", unit: "u1" },
      release: "v0.1.0",
      env: "staging",
      time: "2026-12-04T07:00:00.000Z",
    });
  });

  it("reports uncaught errors and rejections until uninstalled", () => {
    const { sent, reporter } = setup();
    const target = new EventTarget();
    const uninstall = reporter.install(target);
    const rejection = Object.assign(new Event("unhandledrejection"), { reason: "network down" });
    target.dispatchEvent(rejection);
    expect(sent[0]).toMatchObject({
      message: "network down",
      context: { source: "unhandledrejection" },
    });
    uninstall();
    target.dispatchEvent(rejection);
    expect(sent).toHaveLength(1);
  });
});

it("omits URL queries in all error fields and nested context", () => {
  const sent: ErrorReport[] = [];
  const url = "/lookup?cardCode=SYNTHETIC_CARD_SENTINEL&more=private";
  const reporter = createReporter({
    release: "v1",
    env: "test",
    transport: (report) => sent.push(report),
    path: () => url,
  });
  const error = new Error(`GET https://example.test${url} failed`);
  error.name = `Request ${url}`;
  error.stack = `at https://example.test${url}\nat ${url}`;
  reporter.capture(error, { nested: [url], cardCode: "SYNTHETIC_CARD_SENTINEL" });
  expect(JSON.stringify(sent)).not.toContain("SYNTHETIC_CARD_SENTINEL");
  expect(sent[0]?.path).toBe("/lookup");
  expect(sent[0]?.message).toBe("GET https://example.test/lookup failed");
});

it("omits scanned codes from lookup refusal reports", () => {
  const sent: ErrorReport[] = [];
  const reporter = createReporter({
    release: "v1",
    env: "test",
    transport: (report) => sent.push(report),
    path: () => "/teller-desk/deposit",
  });
  reporter.capture(new Error("POST /savings/cards/lookup 403"), {
    body: { cardCode: "SYNTHETIC_CARD_SENTINEL" },
  });
  expect(sent).toHaveLength(1);
  expect(JSON.stringify(sent)).not.toContain("SYNTHETIC_CARD_SENTINEL");
});
