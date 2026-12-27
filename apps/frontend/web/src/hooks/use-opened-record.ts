import { useLocation } from "@tanstack/react-router";

declare module "@tanstack/react-router" {
  interface HistoryState {
    /** The record a page opens on arrival. An opaque id: never a name, because the browser keeps this state. */
    open?: string;
  }
}

type Opened = { id: string; name: string };
let latest: Opened | undefined;

/** The history state that makes a page open `record`. The name stays in memory and is gone after a reload. */
export function openRecord(record: Opened) {
  latest = record;
  return { open: record.id };
}

/** The record this page was asked to open. `key` changes with every request, also for the same record. */
export function useOpenedRecord() {
  const id = useLocation({ select: ({ state }) => state.open });
  const visit = useLocation({
    select: ({ state: { open, __TSR_key: key } }) => (open ? key : undefined),
  });
  return { id, key: visit, name: latest?.id === id ? latest?.name : undefined };
}
