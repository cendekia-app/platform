import type { StudentExamHappened } from "@cendekia/api-client/exam";

type Kind = StudentExamHappened["kind"];
type Entry = { kind: Kind; at: number; seconds?: number };

/** The most one report carries. */
const perReport = 20;
/** The same thing again within this time is one event, such as a paste key that is held down. */
const sameWithin = 3000;

/** What happened during an exam, kept until the server has it. Nothing here says what was copied or typed. */
export function createEventLog() {
  const entries = new Map<string, Entry>();
  const last: Partial<Record<Kind, number>> = {};
  return {
    /** The id of the event, or nothing when it only repeats the one before. */
    note(kind: Kind) {
      const at = Date.now();
      if (at - (last[kind] ?? -Infinity) < sameWithin) return undefined;
      last[kind] = at;
      const id = crypto.randomUUID();
      entries.set(id, { kind, at });
      return id;
    },
    /** Sent again under the same id, so the server only learns how long it took. */
    ended(id: string, { kind, at }: { kind: Kind; at: number }) {
      entries.set(id, { kind, at, seconds: Math.round((Date.now() - at) / 1000) });
    },
    /** What to send now, and what to call once it has arrived. */
    batch() {
      const sent = [...entries].slice(0, perReport);
      const events = sent.map(([id, { at, ...entry }]) => ({
        id,
        ...entry,
        ago: Math.max(0, Math.round((Date.now() - at) / 1000)),
      }));
      const arrived = () => {
        for (const [id, entry] of sent) if (entries.get(id) === entry) entries.delete(id);
      };
      return { events, arrived };
    },
  };
}
