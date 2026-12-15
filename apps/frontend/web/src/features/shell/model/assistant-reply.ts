import type { AssistantScript } from "./shell-repository";

const fold = (text: string) => text.toLocaleLowerCase("id-ID").replace(/\s+/g, " ").trim();

/**
 * The scripted answer to a question: the answer of the suggestion asked, matched case- and space-insensitively, or
 * null when the script has none, so the panel says it cannot answer that yet instead of making one up.
 */
export function assistantReply(script: AssistantScript, question: string): string | null {
  const asked = fold(question);
  return script.suggestions.find((s) => fold(s.prompt) === asked)?.answer ?? null;
}
