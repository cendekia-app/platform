import { HouseIcon } from "@phosphor-icons/react";
import { describe, expect, it } from "vitest";

import type { PagePath } from "~/lib/page-path";

import { matchesQuery, searchFeatures } from "./feature-search";

const item = (route: PagePath, label: string) => ({
  route,
  label: () => label,
  icon: HouseIcon,
  lenses: [],
});
const system = (label: string, items: ReturnType<typeof item>[]) => ({
  label: () => label,
  groups: [{ items }],
});
const nav = [
  system("Tabungan", [
    item("/savings/withdrawals", "Setoran Kelas"),
    item("/savings/accounts", "Rekening"),
  ]),
  system("Data Induk", [item("/people-data/students", "Peserta Didik")]),
];
const routes = (query: string) => searchFeatures(nav, query).map((m) => m.route);

describe("searchFeatures", () => {
  it.each([
    [
      "every page for an empty query",
      "",
      ["/savings/withdrawals", "/savings/accounts", "/people-data/students"],
    ],
    ["a label", "rekening", ["/savings/accounts"]],
    ["any case", "SETORAN", ["/savings/withdrawals"]],
    ["the system name", "tabungan", ["/savings/withdrawals", "/savings/accounts"]],
    ["every word, in any order", "kelas setoran", ["/savings/withdrawals"]],
    ["accents ignored", "pésérta", ["/people-data/students"]],
    ["nothing for a word no page has", "gaji", []],
  ])("finds %s", (_, query, expected) => {
    expect(routes(query)).toEqual(expected);
  });

  it("matches and distinguishes colliding labels using their existing groups", () => {
    const savings = [
      {
        label: () => "Tabungan",
        groups: [
          {
            label: () => "Tabungan Anak",
            items: [item("/family-savings/passbook", "Buku Tabungan")],
          },
          {
            label: () => "Tabungan Saya",
            items: [item("/student-savings/history", "Buku Tabungan")],
          },
        ],
      },
    ];
    expect(searchFeatures(savings, "buku").map(({ route, group }) => [route, group])).toEqual([
      ["/family-savings/passbook", "Tabungan Anak"],
      ["/student-savings/history", "Tabungan Saya"],
    ]);
    expect(searchFeatures(savings, "buku anak").map(({ route, group }) => [route, group])).toEqual([
      ["/family-savings/passbook", "Tabungan Anak"],
    ]);
    expect(searchFeatures(savings, "tabungan").map(({ route }) => route)).toEqual([
      "/family-savings/passbook",
      "/student-savings/history",
    ]);
  });

  it("does not add group matching or text to an ordinary unique result", () => {
    const savings = [
      {
        label: () => "Tabungan",
        groups: [{ label: () => "Kas", items: [item("/savings/withdrawals", "Setoran Kelas")] }],
      },
    ];
    expect(searchFeatures(savings, "kas")).toEqual([]);
    expect(searchFeatures(savings, "setoran")[0]?.group).toBeUndefined();
  });

  it("names each page's system", () => {
    expect(searchFeatures(nav, "peserta")).toEqual([
      {
        route: "/people-data/students",
        label: "Peserta Didik",
        icon: HouseIcon,
        system: "Data Induk",
      },
    ]);
  });
});

describe("matchesQuery", () => {
  it.each([
    ["Asisten AI", "", true],
    ["Asisten AI", "asis", true],
    ["Mode gelap", "GELAP mode", true],
    ["Mode gelap", "terang", false],
  ])("%s for %j is %s", (text, query, matches) => {
    expect(matchesQuery(text, query)).toBe(matches);
  });
});
