import { useLayoutEffect, useState } from "react";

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
 * Returns the Radix focus and outside-interaction handlers to compose into the overlay's content. Render
 * `<FocusOpener focusReturn={...} />` as the portal's first child too, before the content, so a child's `autoFocus`
 * cannot hide the opener and the content keeps a single child for `asChild`.
 */
export function useFocusReturn() {
  // Plain state behind stable functions, so `FocusOpener` runs its effect once per opening.
  const [focusReturn] = useState(createFocusReturn);
  return focusReturn;
}

function createFocusReturn() {
  let opener: Opener | null = null;
  let captured = false;
  let leftByOutside = false;
  // Counts captures and releases, so a release cancels when a capture follows it in the same task.
  let openings = 0;

  /** Records what had focus as the overlay opened, once per opening. */
  function capture() {
    openings += 1;
    if (captured) return;
    captured = true;
    leftByOutside = false;
    const element = document.activeElement;
    opener =
      element instanceof HTMLElement && element !== document.body
        ? {
            element,
            key: element.closest("[data-focus-key]")?.getAttribute("data-focus-key") ?? null,
          }
        : null;
  }

  /**
   * The content unmounted: the next opening records its own opener. Waits a microtask, because StrictMode replays the
   * effect at once, after a child's `autoFocus` has moved focus; the replay's `capture` cancels the reset.
   */
  function release() {
    const opening = ++openings;
    queueMicrotask(() => {
      if (opening === openings) captured = false;
    });
  }

  /** Radix skips this when a child took focus first (`autoFocus`), which is why `FocusOpener` captures earlier. */
  function onOpenAutoFocus() {
    capture();
  }

  /** Notes a press or focus outside the overlay, which closes a non-modal one. */
  function onInteractOutside() {
    leftByOutside = true;
  }

  function onCloseAutoFocus(event: Event) {
    // A non-modal overlay closed by the person focusing something outside it: that element keeps focus. A modal one
    // leaves nothing outside focusable, so focus is on the body and still goes back to the opener.
    const moved =
      document.activeElement instanceof HTMLElement && document.activeElement !== document.body;
    const outside = leftByOutside;
    leftByOutside = false;
    captured = false;
    const recorded = opener;
    opener = null;
    if (outside && moved) return;
    const { candidates, stale } = returnCandidates(recorded);
    // A disabled or hidden control ignores focus(), so try each until one takes it.
    const target = candidates.find((candidate) => {
      candidate.focus({ preventScroll: true });
      return document.activeElement === candidate;
    });
    // Radix would focus its trigger, which may now be the node of another record; nowhere is better than that.
    if (!target) {
      if (stale) event.preventDefault();
      return;
    }
    event.preventDefault();
    target.scrollIntoView({ block: "nearest" });
  }

  return { capture, release, onOpenAutoFocus, onInteractOutside, onCloseAutoFocus };
}

/**
 * Render first inside an overlay's content: its layout effect runs before a later child's `autoFocus` moves focus, so
 * the opener is recorded even when Radix then skips `onOpenAutoFocus`.
 */
export function FocusOpener({ focusReturn }: { focusReturn: ReturnType<typeof useFocusReturn> }) {
  useLayoutEffect(() => {
    focusReturn.capture();
    return focusReturn.release;
  }, [focusReturn]);
  return null;
}

/**
 * The opener while it is still on the page, otherwise the focusable controls of the row with the same key. `stale`
 * says the recorded opener no longer stands for its record (removed, or its node now shows another one).
 */
function returnCandidates(opener: Opener | null): { candidates: HTMLElement[]; stale: boolean } {
  if (!opener) return { candidates: [], stale: false };
  // A list update can hand the opener's node to another record; only a node still in the opener's row counts.
  const sameRow =
    (opener.element.closest("[data-focus-key]")?.getAttribute("data-focus-key") ?? null) ===
    opener.key;
  if (opener.element.isConnected && sameRow) return { candidates: [opener.element], stale: false };
  if (!opener.key) return { candidates: [], stale: true };
  const keyed = document.querySelector<HTMLElement>(`[data-focus-key="${CSS.escape(opener.key)}"]`);
  if (!keyed) return { candidates: [], stale: true };
  const inside = [...keyed.querySelectorAll<HTMLElement>(focusable)];
  return { candidates: keyed.matches(focusable) ? [keyed, ...inside] : inside, stale: true };
}
