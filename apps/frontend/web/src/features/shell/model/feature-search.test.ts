import { HouseIcon } from "@phosphor-icons/react";
import { describe, expect, it } from "vitest";

import { matchesQuery, searchFeatures } from "./feature-search";

const item = (route: string, label: string) => ({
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
  system("Tabungan", [item("/a", "Setoran Kelas"), item("/b", "Rekening")]),
  system("Data Induk", [item("/c", "Peserta Didik")]),
];
const routes = (query: string) => searchFeatures(nav, query).map((m) => m.route);

describe("searchFeatures", () => {
  it.each([
    ["every page for an empty query", "", ["/a", "/b", "/c"]],
    ["a label", "rekening", ["/b"]],
    ["any case", "SETORAN", ["/a"]],
    ["the system name", "tabungan", ["/a", "/b"]],
    ["every word, in any order", "kelas setoran", ["/a"]],
    ["accents ignored", "pésérta", ["/c"]],
    ["nothing for a word no page has", "gaji", []],
  ])("finds %s", (_, query, expected) => {
    expect(routes(query)).toEqual(expected);
  });

  it("matches and distinguishes colliding labels using their existing groups", () => {
    const savings = [
      {
        label: () => "Tabungan",
        groups: [
          { label: () => "Tabungan Anak", items: [item("/family", "Buku Tabungan")] },
          { label: () => "Tabungan Saya", items: [item("/student", "Buku Tabungan")] },
        ],
      },
    ];
    expect(searchFeatures(savings, "buku").map(({ route, group }) => [route, group])).toEqual([
      ["/family", "Tabungan Anak"],
      ["/student", "Tabungan Saya"],
    ]);
    expect(searchFeatures(savings, "buku anak").map(({ route, group }) => [route, group])).toEqual([
      ["/family", "Tabungan Anak"],
    ]);
    expect(searchFeatures(savings, "tabungan").map(({ route }) => route)).toEqual([
      "/family",
      "/student",
    ]);
  });

  it("does not add group matching or text to an ordinary unique result", () => {
    const savings = [
      {
        label: () => "Tabungan",
        groups: [{ label: () => "Kas", items: [item("/class", "Setoran Kelas")] }],
      },
    ];
    expect(searchFeatures(savings, "kas")).toEqual([]);
    expect(searchFeatures(savings, "setoran")[0]?.group).toBeUndefined();
  });

  it("names each page's system", () => {
    expect(searchFeatures(nav, "peserta")).toEqual([
      { route: "/c", label: "Peserta Didik", icon: HouseIcon, system: "Data Induk" },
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
