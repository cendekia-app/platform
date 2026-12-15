import { scenario, type TenantScenario } from "./scenario";
import { type DemoData, seedTenant } from "./seed";

/**
 * The demo tenant's records in memory, behind the demo adapters of the repository ports. Reads return the current
 * snapshot; a write replaces it with a new one (never edit a snapshot in place) and tells every subscriber, which is
 * how TanStack Query learns to refetch. Nothing is stored in the browser: a reload, like reset, starts from the seed.
 */
export interface DemoStore {
  read(): DemoData;
  write(next: DemoData): void;
  /** Calls the listener after every write and reset; returns the unsubscribe. */
  subscribe(listener: () => void): () => void;
  /** Back to the seeded records. */
  reset(): void;
}

export function createDemoStore(tenant: TenantScenario): DemoStore {
  const seed = () => seedTenant(tenant, scenario.schoolYear);
  let data = seed();
  const listeners = new Set<() => void>();
  const replace = (next: DemoData) => {
    data = next;
    for (const listener of listeners) listener();
  };

  return {
    read: () => data,
    write: replace,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    reset: () => replace(seed()),
  };
}
