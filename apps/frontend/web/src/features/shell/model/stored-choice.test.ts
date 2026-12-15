import { afterEach, describe, expect, it, vi } from "vitest";

import { readChoice, saveChoice } from "./stored-choice";

const denied = () => {
  throw new DOMException("The operation is insecure.", "SecurityError");
};

describe("stored choices", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
  });

  it("reads back an allowed choice", () => {
    saveChoice("pick", "dark");
    expect(readChoice("pick", ["light", "dark"])).toBe("dark");
  });

  it.each([
    ["nothing stored", null],
    ["a value outside the allowed ones", "blue"],
  ])("reads %s as no choice", (_, stored) => {
    if (stored) localStorage.setItem("pick", stored);
    expect(readChoice("pick", ["light", "dark"])).toBeNull();
  });

  it("treats storage the browser refuses as no choice and skips the write", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(denied);
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(denied);
    expect(readChoice("pick", ["light", "dark"])).toBeNull();
    expect(() => saveChoice("pick", "dark")).not.toThrow();
  });
});
