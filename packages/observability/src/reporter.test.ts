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
