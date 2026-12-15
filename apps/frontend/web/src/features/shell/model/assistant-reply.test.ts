import { describe, expect, it } from "vitest";

import { assistantReply } from "./assistant-reply";

const script = {
  suggestions: [{ prompt: "Apa yang perlu saya periksa hari ini?", answer: "Rapor menunggu." }],
};

describe("assistantReply", () => {
  it.each([
    ["the suggestion as offered", "Apa yang perlu saya periksa hari ini?", "Rapor menunggu."],
    [
      "the same words in other case and spacing",
      "  apa yang perlu SAYA periksa   hari ini? ",
      "Rapor menunggu.",
    ],
    ["a question the script has no answer for", "Berapa saldo kas?", null],
  ])("%s", (_, question, reply) => {
    expect(assistantReply(script, question)).toBe(reply);
  });
});
