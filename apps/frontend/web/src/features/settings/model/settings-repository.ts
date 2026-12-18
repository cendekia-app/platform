export type Policy = {
  key: string;
  module: string;
  label: string;
  value: string;
  effective: string;
  isDefault: boolean;
  locked?: boolean;
  pending?: string;
  scheduled?: string;
  reason?: string;
};

export type NumberSeries = {
  key: string;
  label: string;
  format: string;
  example: string;
  next: string;
  resets: string;
};

/** Read-only until the settings contract supplies a persistence boundary. */
export interface SettingsSnapshot {
  readonly today: string;
  readonly policies: readonly Policy[];
  readonly series: readonly NumberSeries[];
}

export interface SettingsRepository {
  /** Null until the settings API can serve the active unit. */
  read(unitId: string | null): Promise<SettingsSnapshot | null>;
}
