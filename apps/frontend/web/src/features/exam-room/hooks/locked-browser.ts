type Security = { configKey?: string; updateKeys?: (done: () => void) => void };

const security = () =>
  (window as { SafeExamBrowser?: { security?: Security } }).SafeExamBrowser?.security;

export const inLockedBrowser = () => security() !== undefined;

/** What Safe Exam Browser says about this page and its settings; the server knows what it has to be. */
export const lockedBrowserProof = () =>
  new Promise<string>((resolve) => {
    const keys = security();
    if (!keys?.updateKeys) return resolve(keys?.configKey ?? "");
    keys.updateKeys(() => resolve(security()?.configKey ?? ""));
    return undefined;
  });

/** The proof is about the address the page was loaded from, and inside the portal that is another page. */
export const loadedHere = () => {
  const [load] = performance.getEntriesByType("navigation");
  return !load || load.name === location.href;
};
