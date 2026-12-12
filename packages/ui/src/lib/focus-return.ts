import { useRef } from "react";

const focusable = "button, a[href], input, select, textarea, [tabindex]";

type Opener = { element: HTMLElement; key: string | null };

/**
 * Sends focus back to where it was when an overlay closes. Radix returns focus to its own trigger, but a dialog opened
 * from code has no trigger, and after an action the opener is often gone (a row leaves a filtered list). The overlay
 * remembers the element that had focus as it opened; on close it focuses that element or, when it was removed, the
 * element that now carries the same `data-focus-key` as the opener's row or card.
 *
 * Returns the two Radix focus handlers to compose into the overlay's content.
 */
export function useFocusReturn() {
  const opener = useRef<Opener | null>(null);

  function onOpenAutoFocus() {
    const element = document.activeElement;
    opener.current =
      element instanceof HTMLElement && element !== document.body
        ? {
            element,
            key: element.closest("[data-focus-key]")?.getAttribute("data-focus-key") ?? null,
          }
        : null;
  }

  function onCloseAutoFocus(event: Event) {
    const candidates = returnCandidates(opener.current);
    opener.current = null;
    // A disabled or hidden control ignores focus(), so try each until one takes it.
    const target = candidates.find((candidate) => {
      candidate.focus({ preventScroll: true });
      return document.activeElement === candidate;
    });
    if (!target) return;
    event.preventDefault();
    target.scrollIntoView({ block: "nearest" });
  }

  return { onOpenAutoFocus, onCloseAutoFocus };
}

/** The opener while it is still on the page, otherwise the focusable controls of the row with the same key. */
function returnCandidates(opener: Opener | null): HTMLElement[] {
  if (!opener) return [];
  if (opener.element.isConnected) return [opener.element];
  if (!opener.key) return [];
  const keyed = document.querySelector<HTMLElement>(`[data-focus-key="${CSS.escape(opener.key)}"]`);
  if (!keyed) return [];
  const inside = [...keyed.querySelectorAll<HTMLElement>(focusable)];
  return keyed.matches(focusable) ? [keyed, ...inside] : inside;
}
