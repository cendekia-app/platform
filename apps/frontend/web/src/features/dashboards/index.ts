// Beranda's dashboards: the principal's whole-school overview and the foundation's view across its institutions.
export { FoundationHome, SchoolHome } from "./components/beranda";
export { dashboardsApi } from "./hooks/dashboards-api";
export type {
  DashboardRepository,
  FoundationOverview,
  SchoolOverview,
} from "./model/dashboard-repository";
