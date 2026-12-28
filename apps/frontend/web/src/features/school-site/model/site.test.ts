import type { SitePage } from "@cendekia/api-client/communication";
import { describe, expect, it } from "vitest";

import { ownPage, pageLines, slugOf, titleProblem } from "./site";

const page = (slug: string, place = 10): SitePage => ({
  pageId: slug,
  version: 1,
  slug,
  title: slug,
  body: "x",
  place,
  live: false,
  changed: false,
});

describe("pages of a school site", () => {
  it("offers a usual page until it is written", () => {
    const lines = pageLines([page("kantin", 120), page("profil")]);
    expect(lines.slice(0, 2).map(({ slug }) => slug)).toEqual(["kantin", "profil"]);
    expect(lines.filter(({ slug }) => slug === "profil")).toHaveLength(1);
    expect(lines.slice(2).every(({ page: written, hint }) => !written && hint)).toBe(true);
  });

  it("puts a page of its own last", () => {
    expect(ownPage([]).place).toBe(120);
    expect(ownPage([page("kantin", 130)]).place).toBe(140);
    expect(ownPage([page("kantin", 1000)]).place).toBe(1000);
  });

  it("makes an address from any title", () => {
    expect(slugOf("  Jam Sekolah & Libur ")).toBe("jam-sekolah-libur");
    expect(slugOf("Tahfizh Qur’an")).toBe("tahfizh-quran");
    expect(slugOf(`${"a".repeat(39)} b`)).toBe("a".repeat(39));
    expect(slugOf("المدرسة")).toBe("");
  });

  it("refuses an address that is taken or empty", () => {
    expect(titleProblem("kantin", [page("kantin")])).toBeTruthy();
    expect(titleProblem("berita", [])).toBeTruthy();
    expect(titleProblem("", [])).toBeTruthy();
    expect(titleProblem("kantin", [])).toBeUndefined();
  });
});
