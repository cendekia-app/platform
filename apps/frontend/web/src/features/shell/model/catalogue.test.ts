import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { lensOrder, sections, systems } from "./catalogue";

const features = sections.flatMap((s) =>
  s.features.map((f) => ({ id: `${s.id}.${f.key}`, section: s, feature: f })),
);
/** The ids of the features that break `rule`, so a failure names them. */
const breaking = (rule: (entry: (typeof features)[number]) => boolean) =>
  features.filter((entry) => !rule(entry)).map((entry) => entry.id);

describe("catalogue", () => {
  it.each([
    ["id", "Layanan", "Akun"],
    ["en", "Services", "Account"],
    ["ar", "الخدمات", "الحساب"],
  ] as const)(
    "names institutional services separately from personal account in %s",
    (locale, service, account) => {
      expect(m.nav_cendekia_account({}, { locale })).toBe(service);
      expect(m.nav_account({}, { locale })).toBe(account);
    },
  );

  it("uses the same institutional label for the full and compact rail", () => {
    const services = systems.find((system) => system.key === "account");
    expect(services?.label()).toBe("Layanan");
    expect(services?.short()).toBe("Layanan");
  });
  it("names every section once and every feature once inside its section", () => {
    expect(new Set(sections.map((s) => s.id)).size).toBe(sections.length);
    expect(new Set(features.map((f) => f.id)).size).toBe(features.length);
  });

  it("gives a route to one page only: sections that share a route share its permission", () => {
    const permissionOf = new Map<string, string>();
    for (const { feature } of features) {
      permissionOf.set(feature.route, permissionOf.get(feature.route) ?? feature.permission);
    }
    expect(breaking(({ feature }) => /^\/[a-z][a-z0-9/-]*$/.test(feature.route))).toEqual([]);
    expect(
      breaking(({ feature }) => permissionOf.get(feature.route) === feature.permission),
    ).toEqual([]);
  });

  it("declares permission resources and flags the way specs 0005 and 0006 name them", () => {
    expect(breaking(({ feature }) => /^[a-z]+\.[a-z_]+$/.test(feature.permission))).toEqual([]);
    expect(
      breaking(
        ({ feature }) =>
          (feature.flag ?? "a.b").match(/^[a-z][a-z0-9]*\.[a-z][a-z0-9_]*$/) !== null,
      ),
    ).toEqual([]);
  });

  it("offers at least one lens on every page, in lens order", () => {
    expect(breaking(({ feature }) => feature.lenses.length > 0)).toEqual([]);
    expect(
      breaking(
        ({ feature }) =>
          feature.lenses.join() === lensOrder.filter((l) => feature.lenses.includes(l)).join(),
      ),
    ).toEqual([]);
  });

  it("offers Pribadi only on pages a guardian has a stake in", () => {
    const family = new Set(["student-savings", "student-learning", "messaging"]);
    expect(
      breaking(
        ({ section, feature }) =>
          !feature.lenses.includes("pribadi") ||
          section.id.startsWith("family-") ||
          family.has(section.id),
      ),
    ).toEqual([]);
  });

  it("puts every section and placed page in a system of the rail", () => {
    const rail = new Set(systems.map((s) => s.key));
    expect(
      breaking(({ section, feature }) => rail.has(feature.place?.system ?? section.system)),
    ).toEqual([]);
  });

  it("labels every page in Title Case, without the word pilot or a lowercase dan", () => {
    expect(
      breaking(({ feature }) => {
        const label = feature.label();
        return !/pilot|\bdan\b/i.test(label) && label.split(" ").every((w) => /^[A-Z0-9e]/.test(w));
      }),
    ).toEqual([]);
  });
});
