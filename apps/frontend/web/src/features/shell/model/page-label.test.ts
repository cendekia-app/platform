import { describe, expect, it } from "vitest";

import { isListedPath, pageLabel, routeOfPath } from "./page-label";

describe("pageLabel", () => {
  it.each([
    ["a catalogue page", "/people-data/students", "Murid"],
    ["a Beranda page", "/tasks", "Tugas"],
    ["an account page", "/my-account/appearance", "Tampilan"],
    ["any other address", "/tidak-ada", undefined],
  ])("names %s", (_, route, label) => {
    expect(pageLabel(route)?.()).toBe(label);
  });
});

describe("routeOfPath", () => {
  it.each([
    ["/People-Data/Students/", "/people-data/students"],
    ["/", "/"],
    ["", "/"],
  ])("spells %s as %s", (pathname, route) => {
    expect(routeOfPath(pathname)).toBe(route);
  });
});

describe("isListedPath", () => {
  it("opens the person's own account pages whatever the spelling", () => {
    expect(isListedPath("/My-Account/Security/")).toBe(true);
    expect(isListedPath("/my-account/billing")).toBe(false);
  });
});
