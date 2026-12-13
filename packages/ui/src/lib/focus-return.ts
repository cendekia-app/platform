import { useRef } from "react";

const focusable = "button, a[href], input, select, textarea, [tabindex]";

type Opener = { element: HTMLElement; key: string | null };

/**
 * Sends focus back to where it was when an overlay closes. Radix returns focus to its own trigger, but a dialog opened
 * from code has no trigger, and after an action the opener is often gone (a row leaves a filtered list). The overlay
 * remembers the element that had focus as it opened; on close it focuses that element or, when it was removed, the
 * element that now carries the same `data-focus-key` as the opener's row or card, also when a list update gave the
 * opener's node to another record. When the person closed a non-modal
 * overlay by moving to something outside it, focus stays where they put it.
 *
 * Returns the Radix focus and outside-interaction handlers to compose into the overlay's content.
 */
export function useFocusReturn() {
  const opener = useRef<Opener | null>(null);
  const leftByOutside = useRef(false);

  function onOpenAutoFocus() {
    leftByOutside.current = false;
    const element = document.activeElement;
    opener.current =
      element instanceof HTMLElement && element !== document.body
        ? {
            element,
            key: element.closest("[data-focus-key]")?.getAttribute("data-focus-key") ?? null,
          }
        : null;
  }

  /** Notes a press or focus outside the overlay, which closes a non-modal one. */
  function onInteractOutside() {
    leftByOutside.current = true;
  }

  function onCloseAutoFocus(event: Event) {
    // A non-modal overlay closed by the person focusing something outside it: that element keeps focus. A modal one
    // leaves nothing outside focusable, so focus is on the body and still goes back to the opener.
    const moved =
      document.activeElement instanceof HTMLElement && document.activeElement !== document.body;
    const outside = leftByOutside.current;
    leftByOutside.current = false;
    if (outside && moved) {
      opener.current = null;
      return;
    }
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

  return { onOpenAutoFocus, onInteractOutside, onCloseAutoFocus };
}

/** The opener while it is still on the page, otherwise the focusable controls of the row with the same key. */
function returnCandidates(opener: Opener | null): HTMLElement[] {
  if (!opener) return [];
  // A list update can hand the opener's node to another record; only a node still in the opener's row counts.
  const sameRow =
    (opener.element.closest("[data-focus-key]")?.getAttribute("data-focus-key") ?? null) ===
    opener.key;
  if (opener.element.isConnected && sameRow) return [opener.element];
  if (!opener.key) return [];
  const keyed = document.querySelector<HTMLElement>(`[data-focus-key="${CSS.escape(opener.key)}"]`);
  if (!keyed) return [];
  const inside = [...keyed.querySelectorAll<HTMLElement>(focusable)];
  return keyed.matches(focusable) ? [keyed, ...inside] : inside;
}
