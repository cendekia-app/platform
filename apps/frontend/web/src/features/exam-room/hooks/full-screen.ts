/** Phones and tablets of Apple have no full screen for a page, so there nothing is asked. */
export const needsFullScreen = () => document.fullscreenEnabled && !document.fullscreenElement;

type KeyboardLock = { keyboard?: { lock?: () => Promise<void> } };

/** Call it from a press of the student, or the browser refuses. */
export async function enterFullScreen() {
  if (!needsFullScreen()) return;
  try {
    await document.documentElement.requestFullscreen({ navigationUI: "hide" });
    // Chrome and Edge then keep Alt+Tab and the Windows key inside the page; a long Escape still leaves.
    await (navigator as KeyboardLock).keyboard?.lock?.();
  } catch {
    /* The cover stays until the student presses again. */
  }
}

export function leaveFullScreen() {
  if (document.fullscreenElement) void document.exitFullscreen().catch(() => undefined);
}
