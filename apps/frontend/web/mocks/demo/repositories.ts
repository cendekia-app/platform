import type { Repositories } from "~/api/repositories";

import { recordCollectiveDeposit } from "./savings";
import { scenario } from "./scenario";
import { createDemoStore, type DemoStore } from "./store";

/** The demo adapter of every repository port, reading and writing the demo store. */
export function createDemoRepositories(
  store: DemoStore,
  newId: () => string = () => crypto.randomUUID(),
): Repositories {
  return {
    savings: {
      async recordCollectiveDeposit(form, idempotencyKey) {
        const { data, deposit } = recordCollectiveDeposit(
          store.read(),
          form,
          idempotencyKey,
          newId,
        );
        store.write(data);
        return deposit;
      },
    },
  };
}

/**
 * Starts the demo for the app on the scenario's first tenant: its adapters, with onChange called after every change
 * so the app refetches.
 */
export function startDemo(onChange: () => void): Repositories {
  const store = createDemoStore(scenario.tenants[0]!);
  store.subscribe(onChange);
  return createDemoRepositories(store);
}
