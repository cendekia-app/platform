import { savingsApi, type SavingsRepository } from "~/features/savings";

/** Every feature's repository port. Only the composition root (main.tsx) chooses the adapters behind them. */
export type Repositories = { savings: SavingsRepository };

/** The adapters on the real API: the default everywhere but mock mode. */
export const apiRepositories: Repositories = { savings: savingsApi };
