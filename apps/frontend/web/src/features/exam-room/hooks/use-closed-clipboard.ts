import { type ClipboardEvent, type DragEvent, type SyntheticEvent, useEffect, useRef } from "react";

import type { Presence } from "./use-presence";

/** Nobody types this many signs in one keystroke; a program that fills in an answer does. */
const atOnce = 40;

const inText = ({ target }: SyntheticEvent) =>
  target instanceof HTMLTextAreaElement || target instanceof HTMLInputElement;

/**
 * Keeps questions in and answers from elsewhere out of a guarded exam. A student may still move their own text around
 * within an answer.
 */
export function useClosedClipboard({ guarded, note }: Pick<Presence, "guarded" | "note">) {
  const own = useRef("");
  useEffect(() => {
    if (!guarded) return undefined;
    const print = () => note("copied");
    const key = (event: KeyboardEvent) => event.key === "PrintScreen" && note("copied");
    window.addEventListener("beforeprint", print);
    window.addEventListener("keyup", key);
    return () => {
      window.removeEventListener("beforeprint", print);
      window.removeEventListener("keyup", key);
    };
  }, [guarded, note]);
  if (!guarded) return { props: {}, typed: () => undefined };
  const take = (event: ClipboardEvent) => {
    if (inText(event)) {
      own.current = getSelection()?.toString() ?? "";
      return;
    }
    event.preventDefault();
    note("copied");
  };
  const refuse = (event: ClipboardEvent | DragEvent) => {
    const text = "clipboardData" in event ? event.clipboardData.getData("text") : "";
    if (text && text === own.current) return;
    event.preventDefault();
    note("pasted");
  };
  const stop = (event: SyntheticEvent) => event.preventDefault();
  return {
    props: {
      onCopy: take,
      onCut: take,
      onPaste: refuse,
      onDrop: refuse,
      onDragStart: stop,
      onContextMenu: stop,
    },
    typed(before: string, after: string) {
      const movedOwn = own.current !== "" && after.includes(own.current);
      if (after.length - before.length >= atOnce && !movedOwn) note("inserted");
    },
  };
}
