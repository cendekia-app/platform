import { describe, it, expect } from "vitest";

import { greetingFor, firstName } from "./period";
describe("greeting", () => {
  it("follows the hour and greets by first name", () => {
    expect(greetingFor(7, firstName("Hj. Siti Aminah"))).toBe("Selamat pagi, Siti");
    expect(greetingFor(12, "Siti")).toBe("Selamat siang, Siti");
    expect(greetingFor(16, "Siti")).toBe("Selamat sore, Siti");
    expect(greetingFor(20, "Siti")).toBe("Selamat malam, Siti");
  });
});
