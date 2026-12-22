import type { Policy, PolicyChange, PolicyChangeCreate } from "@cendekia/api-client/setting";

export type { Policy, PolicyChange, PolicyChangeCreate };
export type PolicyValue = Policy["value"];

export type NumberSeries = {
  key: string;
  label: string;
  format: string;
  example: string;
  next: string;
  resets: string;
};

export interface SettingsRepository {
  /** Who this adapter writes as, for one that has no signed-in workspace account (the demo). */
  actor?(): string;
  /** Every listed key with what it holds today. */
  policies(unit: string): Promise<Policy[]>;
  /** The latest changes, newest first. */
  changes(unit: string): Promise<PolicyChange[]>;
  /** Names by account ID, for the people who may read them; an unknown account is left out. */
  people(unit: string): Promise<Record<string, string>>;
  /** `key` is one per submission; the same key and body never records twice. */
  propose(unit: string, body: PolicyChangeCreate, key: string): Promise<PolicyChange>;
  approve(unit: string, id: string): Promise<PolicyChange>;
  reject(unit: string, id: string, note: string): Promise<PolicyChange>;
  withdraw(unit: string, id: string): Promise<PolicyChange>;
  /** Null until the numbering screen can read the active unit. */
  numbering(unit: string): Promise<NumberSeries[] | null>;
}
