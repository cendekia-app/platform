import { type ComponentType, lazy, useState } from "react";

/**
 * A component loaded on first render, and a retry that loads it again. React keeps a failed load's error inside the
 * lazy component, so a retry has to build a new one; pair it with a `FeatureBoundary` whose `onRetry` calls it.
 */
export function useRetryableLazy<P extends object>(load: () => Promise<ComponentType<P>>) {
  const make = () => lazy(() => load().then((component) => ({ default: component })));
  const [Component, setComponent] = useState(make);
  return [Component, () => setComponent(make)] as const;
}
