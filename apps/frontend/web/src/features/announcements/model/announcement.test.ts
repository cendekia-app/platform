import { describe, expect, it } from "vitest";

import { audienceName, shareText } from "./announcement";

describe("announcement", () => {
  it("names a class by the name it had", () => {
    expect(audienceName({ audience: "class", classGroupName: "4A" })).toBe("Kelas 4A");
    expect(audienceName({ audience: "staff" })).toBe("Guru dan staf");
  });

  it("shares the title in bold, the text as written and the school", () => {
    expect(shareText({ title: "Libur *besok*", body: "Baris satu\nBaris dua" }, "SD Contoh")).toBe(
      "*Libur besok*\n\nBaris satu\nBaris dua\n\nSD Contoh",
    );
    expect(shareText({ title: "Libur", body: "Isi" }, "")).toBe("*Libur*\n\nIsi");
  });
});
