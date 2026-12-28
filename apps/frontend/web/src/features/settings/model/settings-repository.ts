import type {
  CustomField,
  CustomFieldCreate,
  CustomFieldUpdate,
  NumberSeries,
  NumberSeriesUpdate,
  Policy,
  PolicyChange,
  PolicyChangeCreate,
} from "@cendekia/api-client/setting";

export type { CustomField, CustomFieldCreate, CustomFieldUpdate };
export type { NumberSeries, NumberSeriesUpdate, Policy, PolicyChange, PolicyChangeCreate };
export type PolicyValue = Policy["value"];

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
  /** Every document that gets a number, by code. */
  numbering(unit: string): Promise<NumberSeries[]>;
  /** Refused when `series` changed since it was read. */
  renumber(unit: string, series: NumberSeries, change: NumberSeriesUpdate): Promise<NumberSeries>;
  /** The fields the school added to one kind of record, archived ones too, in the order of the form. */
  fields(unit: string, entity: CustomField["entity"]): Promise<CustomField[]>;
  addField(unit: string, body: CustomFieldCreate, key: string): Promise<CustomField>;
  /** Refused when `field` changed since it was read. */
  editField(unit: string, field: CustomField, change: CustomFieldUpdate): Promise<CustomField>;
  archiveField(unit: string, field: CustomField): Promise<CustomField>;
}
