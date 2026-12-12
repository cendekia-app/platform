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
    const target = returnTarget(opener.current);
    opener.current = null;
    if (!target) return;
    event.preventDefault();
    target.focus({ preventScroll: true });
    target.scrollIntoView({ block: "nearest" });
  }

  return { onOpenAutoFocus, onCloseAutoFocus };
}

function returnTarget(opener: Opener | null): HTMLElement | null {
  if (!opener) return null;
  if (opener.element.isConnected) return opener.element;
  if (!opener.key) return null;
  const keyed = document.querySelector<HTMLElement>(`[data-focus-key="${CSS.escape(opener.key)}"]`);
  if (!keyed) return null;
  return keyed.matches(focusable) ? keyed : keyed.querySelector<HTMLElement>(focusable);
}
