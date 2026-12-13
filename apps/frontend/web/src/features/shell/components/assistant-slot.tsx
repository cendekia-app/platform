import { type ComponentType, lazy, Suspense, useState } from "react";

import { FeatureBoundary } from "~/components/states/feature-boundary";

import type { Conversation } from "../hooks/use-conversation";

type PanelProps = { onClose: () => void; conversation: Conversation };
type Load = () => Promise<{ AssistantPanel: ComponentType<PanelProps> }>;

const loadPanel: Load = () => import("./assistant-panel");

/** A component that loads the panel on first render; React keeps a failed load's error, so a retry needs a new one. */
const lazyPanel = (load: Load) =>
  lazy(() => load().then((module) => ({ default: module.AssistantPanel })));

/**
 * The assistant panel, loaded on first open so its code stays out of the first page load. A panel that fails to load
 * or render shows its own error with a retry, which loads it again; the failure never reaches the route's boundary,
 * so the shell and what it holds in memory, such as unconfirmed deposits, stay as they were.
 */
export function AssistantSlot({ load = loadPanel, ...props }: PanelProps & { load?: Load }) {
  const [Panel, setPanel] = useState(() => lazyPanel(load));
  return (
    <FeatureBoundary onRetry={() => setPanel(() => lazyPanel(load))}>
      <Suspense fallback={null}>
        <Panel {...props} />
      </Suspense>
    </FeatureBoundary>
  );
}
