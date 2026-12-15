import { useMemo, useState } from "react";

/** One exchange: the person's question and Kia's answer. */
type Turn = { id: number; question: string; answer: string };

/**
 * The assistant's conversation: its turns and the unsent draft. The shell holds it above the panel, so moving the
 * panel between the column and the sheet at the 1280 px breakpoint keeps both; only a new conversation clears them.
 */
export function useConversation() {
  const [turns, setTurns] = useState<Turn[]>([]);
  const [draft, setDraft] = useState("");
  return useMemo(
    () => ({
      turns,
      draft,
      setDraft,
      /** Adds an exchange and empties the draft it came from. */
      add: (question: string, answer: string) => {
        setDraft("");
        setTurns((t) => [...t, { id: t.length, question, answer }]);
      },
      restart: () => {
        setTurns([]);
        setDraft("");
      },
    }),
    [turns, draft],
  );
}

export type Conversation = ReturnType<typeof useConversation>;
