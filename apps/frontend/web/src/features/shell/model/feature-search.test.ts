import { HouseIcon } from "@phosphor-icons/react";
import { describe, expect, it } from "vitest";

import { matchesQuery, searchFeatures } from "./feature-search";
import type { RoutedNavSystem } from "./routed-navigation";

const item = (route: string, label: string) => ({
  route,
  label: () => label,
  icon: HouseIcon,
  lenses: [],
});
const system = (label: string, items: ReturnType<typeof item>[]): RoutedNavSystem<string> => ({
  key: "savings",
  label: () => label,
  short: () => label,
  icon: HouseIcon,
  zone: "modules",
  groups: [{ id: "g", label: () => "Transaksi", items }],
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
