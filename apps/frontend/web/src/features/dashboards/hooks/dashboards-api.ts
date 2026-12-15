import type { DashboardRepository } from "../model/dashboard-repository";

/**
 * Demo mode uses synthetic data. In API mode, each read resolves to null and the page shows its unavailable state
 * until the dashboard endpoints are available.
 */
export const dashboardsApi: DashboardRepository = {
  getSchoolOverview: () => Promise.resolve(null),
  getFoundationOverview: () => Promise.resolve(null),
};
