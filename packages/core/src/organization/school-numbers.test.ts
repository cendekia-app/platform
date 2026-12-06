import { describe, expect, it } from "vitest";

import { npsn, nsm } from "./school-numbers";

describe("nsm", () => {
  it("takes 12 digits, separators stripped", () => {
    expect(nsm.parse("1112 3209 0001")).toBe("111232090001");
    expect(nsm.safeParse("11123209000").success).toBe(false);
    expect(nsm.safeParse("NSM harus 12").success).toBe(false);
  });
});

describe("npsn", () => {
  it("takes 8 digits or capital letters, like the backend's CHECK", () => {
    expect(npsn.parse("20214567")).toBe("20214567");
    expect(npsn.parse(" p9963871 ")).toBe("P9963871");
    expect(npsn.safeParse("2021456").success).toBe(false);
    expect(npsn.safeParse("2021-4567").success).toBe(false);
  });
});
