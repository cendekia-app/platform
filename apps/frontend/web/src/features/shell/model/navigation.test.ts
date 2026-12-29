import { describe, expect, it } from "vitest";

import { findFeature, sections } from "./catalogue";
import type { UnitEntitlement } from "./entitlements";
import type { Access } from "./lenses";
import { type NavigationContext, navigationFor, systemOf } from "./navigation";

/** A person who may write everything over every record, so only entitlements and flags decide what shows. */
const everything: Access = {
  roles: ["operator"],
  readOnly: false,
  permissions: sections.flatMap((s) =>
    s.features.flatMap((f) => [
      { key: `${f.permission}.read`, relation: "all" as const },
      { key: `${f.permission}.create`, relation: "all" as const },
    ]),
  ),
};
const allModules: UnitEntitlement[] = [
  ...new Set(sections.flatMap((s) => (s.module ? [s.module] : []))),
].map((module) => ({ module, state: "active" }));
/** Every module active, with finance replaced by `finance`. */
const withFinance = (finance: Partial<Omit<UnitEntitlement, "module">>) => [
  ...allModules.filter((e) => e.module !== "finance"),
  { module: "finance", state: "active" as const, ...finance },
];
const context = (over: Partial<NavigationContext> = {}): NavigationContext => ({
  entitlements: allModules,
  flags: [
    { key: "finance.teller_deposit", enabled: true },
    { key: "finance.cash_custody", enabled: true },
    { key: "finance.day_close", enabled: true },
    { key: "finance.deduction", enabled: true },
    { key: "finance.withdrawal", enabled: true },
    { key: "finance.fees", enabled: true },
    { key: "billing.subscription_invoices", enabled: true },
  ],
  access: everything,
  ...over,
});
/** The catalogue pages listed, leaving out the person's own account pages every navigation carries. */
const catalogueGroups = (nav: ReturnType<typeof navigationFor>) =>
  nav.flatMap((s) => s.groups.filter((g) => g.id !== "my-account"));
const routes = (nav: ReturnType<typeof navigationFor>) =>
  catalogueGroups(nav).flatMap((g) => g.items.map((i) => i.route));
/** A unit with only `module` active. */
const only = (module: string): UnitEntitlement[] => [{ module, state: "active" }];
const moduleOf = (route: string) => findFeature(route)?.section.module;

describe("navigationFor", () => {
  it("AC-006: with finance not active, no finance entry is in the rail or sidebar", () => {
    const entitlements = withFinance({ state: "not_active" });
    const nav = navigationFor(context({ entitlements }));

    expect(routes(nav).filter((r) => moduleOf(r) === "finance")).toEqual([]);
    expect(nav.map((s) => s.key)).not.toContain("savings");
    // Finance keeps its rail entry only for other modules' pages (accounting, the BOS fund).
    expect(routes(navigationFor(context())).some((r) => moduleOf(r) === "finance")).toBe(true);
  });

  it("keeps a lapsed module in the navigation", () => {
    const entitlements = withFinance({ state: "read_only" });
    expect(routes(navigationFor(context({ entitlements })))).toContain("/savings/accounts");
  });

  it("lists only the parts of a module the unit pays for", () => {
    const entitlements = withFinance({ parts: ["fees"] });
    const listed = routes(navigationFor(context({ entitlements })));
    expect(listed).toContain("/billing/invoices");
    expect(listed).not.toContain("/savings/accounts");
  });

  it("shows only the platform when the unit has no module", () => {
    const nav = navigationFor(context({ entitlements: [] }));
    expect(nav.map((s) => s.key)).toEqual(["settings", "account"]);
    expect(routes(nav).every((r) => moduleOf(r) === null)).toBe(true);
  });

  it("hides a page until its rollout flag is on", () => {
    const waiting = [
      "/teller-desk/deposit",
      "/teller-desk/handover",
      "/savings/custody",
      "/savings/handovers",
      "/savings/withdrawals",
      "/savings/deductions",
      "/savings/purposes",
      "/savings/purpose-payments",
      "/savings/closing",
    ];
    const off = routes(navigationFor(context({ flags: [] })));
    expect(off.filter((route) => waiting.includes(route))).toEqual([]);
    expect(routes(navigationFor(context()))).toEqual(expect.arrayContaining(waiting));
  });

  it("hides every page the person has no lens on", () => {
    const teller: Access = {
      roles: ["teller"],
      readOnly: false,
      permissions: [
        { key: "finance.deposit.create", relation: "all" },
        { key: "finance.withdrawal.create", relation: "all" },
      ],
    };
    const nav = navigationFor(context({ access: teller }));
    // Pengaturan stays for the teller's own account pages.
    expect(nav.map((s) => s.key)).toEqual(["savings", "settings"]);
    expect(nav[0]?.groups.map((g) => g.id)).toEqual(["transactions"]);
    expect(routes(nav)).toEqual([
      "/finance/savings",
      "/teller-desk/deposit",
      "/savings/withdrawals",
    ]);
  });

  it("keeps a teller's own custody and handover pages (spec 0005 grants them as own)", () => {
    const teller: Access = {
      roles: ["teller"],
      readOnly: false,
      permissions: [
        { key: "finance.custody.read", relation: "own" },
        { key: "finance.handover.create", relation: "own" },
        { key: "finance.handover.read", relation: "own" },
      ],
    };
    const nav = navigationFor(context({ access: teller }));
    expect(routes(nav)).toEqual(
      expect.arrayContaining(["/teller-desk/mine", "/teller-desk/handover"]),
    );
    expect(
      catalogueGroups(nav)
        .flatMap((g) => g.items)
        .every((i) => i.lenses.includes("kelas")),
    ).toBe(true);
  });

  it("lists a page two sections share once, with the lenses of both", () => {
    const listed = routes(navigationFor(context()));
    expect(listed.filter((r) => r === "/savings/withdrawals")).toHaveLength(1);
    expect(new Set(listed).size).toBe(listed.length);
  });

  it("orders groups the way people work and gathers pages placed in another system", () => {
    const flags = sections.flatMap((s) =>
      s.features.flatMap((f) => (f.flag ? [{ key: f.flag, enabled: true }] : [])),
    );
    const nav = navigationFor(context({ flags }));
    const savings = nav.find((s) => s.key === "savings");
    expect(savings?.groups.map((g) => g.id)).toEqual(["transactions", "cash", "data", "reports"]);
    const students = nav.find((s) => s.key === "students");
    expect(students?.groups.map((g) => g.id)).toEqual([
      "preschool",
      "tahfizh",
      "boarding",
      "inclusive",
      "course",
      "vocational",
      "student-affairs",
      "counseling",
      "graduation",
    ]);
  });

  it("lists a guardian's fee bills in a unit that sells fees without savings", () => {
    const guardian: Access = {
      roles: ["guardian"],
      readOnly: false,
      permissions: [
        { key: "finance.guardian_fee_invoice.read", relation: "own" },
        { key: "finance.passbook.read", relation: "own" },
      ],
    };
    const listed = routes(
      navigationFor(context({ access: guardian, entitlements: withFinance({ parts: ["fees"] }) })),
    );
    expect(listed).toEqual(["/family-fees/invoices"]);
  });

  it("gates a guardian's attendance page by attendance, not by grading", () => {
    const guardian: Access = {
      roles: ["guardian"],
      readOnly: false,
      permissions: [
        { key: "attendance.guardian_day.read", relation: "own" },
        { key: "grading.report_card.read", relation: "own" },
      ],
    };
    const school = (module: string) =>
      navigationFor(context({ access: guardian, entitlements: only(module) })).find(
        (s) => s.key === "academic",
      )?.groups;

    expect(school("attendance")?.map((g) => g.items.map((i) => i.route))).toEqual([
      ["/family-school/attendance"],
    ]);
    expect(school("attendance")?.[0]?.id).toBe("child-school");
    expect(school("grading")?.flatMap((g) => g.items.map((i) => i.route))).toEqual([
      "/family-school/report-card",
    ]);
  });

  it("lists the subscription's invoices in Pantau for a person who only reads them", () => {
    const viewer: Access = {
      roles: ["foundation_board"],
      readOnly: true,
      permissions: [
        { key: "billing.subscription_status.read", relation: "all" },
        { key: "billing.subscription_invoice.read", relation: "all" },
        { key: "billing.subscription_usage.read", relation: "all" },
      ],
    };
    const account = navigationFor(context({ access: viewer, entitlements: [] }));
    expect(catalogueGroups(account).flatMap((g) => g.items)).toEqual([
      expect.objectContaining({ route: "/subscription/invoices", lenses: ["pantau"] }),
    ]);
  });
});

describe("the person's own account", () => {
  const guardian: Access = {
    roles: ["guardian"],
    readOnly: false,
    permissions: [{ key: "finance.passbook.read", relation: "own" }],
  };

  it.each([
    ["a guardian", guardian],
    ["a person with every permission", everything],
  ])("opens Pengaturan with Akun first for %s", (_, access) => {
    const settings = navigationFor(context({ access })).find((s) => s.key === "settings");
    expect(settings?.groups[0]?.id).toBe("my-account");
    expect(settings?.groups[0]?.items.map((i) => i.route)).toEqual([
      "/my-account/profile",
      "/my-account/security",
      "/my-account/appearance",
    ]);
  });

  it("keeps Akun out of the module lists and never lists it twice", () => {
    const nav = navigationFor(context({ access: guardian }));
    const owners = nav.filter((s) => s.groups.some((g) => g.id === "my-account"));
    expect(owners.map((s) => s.key)).toEqual(["settings"]);
    expect(systemOf(nav, "/my-account/security")?.key).toBe("settings");
  });
});

describe("systemOf", () => {
  const nav = navigationFor(context());
  it.each([
    ["/finance/savings", "savings"],
    ["/people-data/students", "data"],
    ["/", undefined],
  ])("finds the system of %s", (route, system) => {
    expect(systemOf(nav, route)?.key).toBe(system);
  });
});

it("keeps the savings task menu out of the homeroom lens", () => {
  const teacher: Access = {
    roles: ["homeroom_teacher"],
    readOnly: false,
    permissions: [{ key: "finance.custody.read", relation: "own" }],
  };
  const items = routes(navigationFor(context({ access: teacher })));
  expect(items).toContain("/savings/custody");
  expect(items).not.toContain("/savings/tasks");
});
