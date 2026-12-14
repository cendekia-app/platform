import type { DashboardRepository } from "../model/dashboard-repository";

/**
 * The dashboards on the API. No endpoint serves these figures yet, so each read resolves to null and the page says the
 * figures are not available (Fariz, 14 Dec 2026: demo data first, the API follows once its spec exists).
 */
export const dashboardsApi: DashboardRepository = {
  getSchoolOverview: () => Promise.resolve(null),
  getFoundationOverview: () => Promise.resolve(null),
};
