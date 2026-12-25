import type { StudentExam, StudentExamPresence } from "@cendekia/api-client/exam";
import { useEffect, useEffectEvent, useRef, useState } from "react";

import { createEventLog } from "../model/event-log";
import { leaveFullScreen, needsFullScreen } from "./full-screen";
import { reportPresence } from "./room-api";

const everyMs = 20_000;
/** A locked student waits for the teacher, so ask more often. */
const heldEveryMs = 5_000;
/** A notification that takes the focus for a moment is not a departure. */
const grace = 1_000;
/** The clock of the server moved by more than the network explains: the teacher gave extra time. */
const drift = 5_000;

/**
 * Tells the server that the student is there. In a guarded exam it also covers the questions while the page is not in
 * front, and notes departures. The server counts them and decides about locking.
 */
export function usePresence({
  child,
  exam,
  deadline,
  onLook,
}: {
  child: string;
  exam: StudentExam;
  deadline: number;
  onLook: () => void;
}) {
  const guarded = exam.guard !== "none";
  /** The locked browser fills the screen by itself. */
  const full = exam.guard === "focus";
  const [log] = useState(createEventLog);
  const [standing, stand] = useState<StudentExamPresence["standing"]>("working");
  const [leaves, count] = useState(0);
  const [covered, cover] = useState(() => full && needsFullScreen());
  const gone = useRef<{ id: string; kind: "left" | "windowed"; at: number }>(undefined);
  const soon = useRef<ReturnType<typeof setTimeout>>(undefined);

  async function report() {
    const { events, arrived } = log.batch();
    try {
      const now = await reportPresence(child, exam.id, events);
      arrived();
      stand(now.standing);
      count(now.leaves);
      const moved = Math.abs(Date.now() + now.secondsLeft * 1000 - deadline) > drift;
      if (now.standing === "over" || (now.standing === "working" && moved)) onLook();
    } catch {
      /* The next report carries the same events. */
    }
  }
  const tick = useEffectEvent(report);
  const note = (kind: Parameters<typeof log.note>[0]) => {
    if (log.note(kind)) void report();
  };
  const leave = useEffectEvent((kind: "left" | "windowed") => {
    if (gone.current) return;
    const id = log.note(kind);
    if (!id) return;
    gone.current = { id, kind, at: Date.now() };
    void report();
  });
  const look = useEffectEvent(() => {
    const hidden = document.visibilityState === "hidden";
    const outside = guarded && !document.hasFocus();
    cover(guarded && (hidden || outside || (full && needsFullScreen())));
    clearTimeout(soon.current);
    if (hidden) return leave("left");
    if (outside) {
      soon.current = setTimeout(() => leave("windowed"), grace);
      return undefined;
    }
    if (gone.current) {
      log.ended(gone.current.id, gone.current);
      gone.current = undefined;
      void report();
      onLook();
    }
    return undefined;
  });

  useEffect(() => {
    const change = () => look();
    const spots = [
      [document, "visibilitychange"],
      [document, "fullscreenchange"],
      [window, "blur"],
      [window, "focus"],
    ] as const;
    for (const [spot, name] of spots) spot.addEventListener(name, change);
    return () => {
      clearTimeout(soon.current);
      for (const [spot, name] of spots) spot.removeEventListener(name, change);
      leaveFullScreen();
    };
  }, []);
  useEffect(() => {
    if (standing === "over" || standing === "moved") return undefined;
    const timer = setInterval(() => void tick(), standing === "held" ? heldEveryMs : everyMs);
    return () => clearInterval(timer);
  }, [standing]);
  useEffect(() => {
    // Only Chrome and Edge tell; elsewhere this stays silent.
    if (guarded && (screen as { isExtended?: boolean }).isExtended) log.note("screens");
    const first = setTimeout(() => void tick());
    return () => clearTimeout(first);
  }, [guarded, log]);
  return { guarded, standing, leaves, covered, note };
}

export type Presence = ReturnType<typeof usePresence>;
