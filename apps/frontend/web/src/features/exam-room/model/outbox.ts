type Waiting = Readonly<Record<string, string>>;

/** What became of one answer: kept by the server, refused for good, or to be tried again. */
export type Outcome = "sent" | "refused" | "again";

export type OutboxState = {
  /** The last answer to each question that the server does not have yet. */
  waiting: Waiting;
  /** The last try did not reach the server. */
  stuck: boolean;
  /** How many answers the server refused, such as after the end. */
  refused: number;
};

/** How long after a lost connection the next try follows. */
export const tryAgainAfter = 4000;

/**
 * Sends answers one after the other and forgets one only when the server has it. A newer answer to the same question
 * replaces the one that waits, so the last one always wins.
 */
export function createOutbox({
  waiting,
  send,
}: {
  waiting: Waiting;
  send: (question: string, answer: string) => Promise<Outcome>;
}) {
  let state: OutboxState = { waiting, stuck: false, refused: 0 };
  let running: Promise<boolean> | undefined;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const listeners = new Set<() => void>();

  function set(part: Partial<OutboxState>) {
    state = { ...state, ...part };
    for (const listener of listeners) listener();
  }
  function later(after: number) {
    clearTimeout(timer);
    timer = setTimeout(() => void flush(), after);
  }
  function settle(question: string, answer: string) {
    const { [question]: now, ...others } = state.waiting;
    if (now === answer) set({ waiting: others });
  }
  async function empty() {
    for (;;) {
      const [next] = Object.entries(state.waiting);
      if (!next) return true;
      const [question, answer] = next;
      // One after the other: the order decides which answer the server keeps.
      // oxlint-disable-next-line no-await-in-loop
      const outcome = await send(question, answer);
      if (outcome === "again") {
        set({ stuck: true });
        later(tryAgainAfter);
        return false;
      }
      set({ stuck: false, refused: state.refused + Number(outcome === "refused") });
      settle(question, answer);
    }
  }
  /** Sends everything that waits now; false when something could not reach the server. */
  function flush(): Promise<boolean> {
    clearTimeout(timer);
    running ??= empty().finally(() => {
      running = undefined;
    });
    return running;
  }

  return {
    state: () => state,
    subscribe: (listener: () => void) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
        if (listeners.size === 0) clearTimeout(timer);
      };
    },
    /** `after` waits for the rest of a text that is being typed. */
    put(question: string, answer: string, after = 0) {
      set({ waiting: { ...state.waiting, [question]: answer } });
      if (!state.stuck) later(after);
    },
    flush,
  };
}
