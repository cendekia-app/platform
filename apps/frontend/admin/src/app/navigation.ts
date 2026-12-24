import { m } from "@cendekia/i18n/messages";
import {
  AdjustmentsHorizontalIcon,
  BanknotesIcon,
  BuildingLibraryIcon,
  CheckBadgeIcon,
  ClipboardDocumentCheckIcon,
  DocumentTextIcon,
  FingerPrintIcon,
  HomeIcon,
  InboxArrowDownIcon,
  LifebuoyIcon,
  MapPinIcon,
  ReceiptPercentIcon,
  RectangleStackIcon,
  ShieldExclamationIcon,
} from "@heroicons/react/24/outline";

/** The console's pages, grouped by the work they serve; the sidebar, the breadcrumb and the search read this. */
export const navigation = [
  {
    label: m.console_group_home,
    items: [{ path: "/", label: m.console_overview, icon: HomeIcon }],
  },
  {
    label: m.console_group_customers,
    items: [
      { path: "/sign-ups", label: m.console_signups, icon: InboxArrowDownIcon },
      { path: "/foundations", label: m.console_foundations, icon: BuildingLibraryIcon },
      { path: "/agreements", label: m.console_agreements, icon: DocumentTextIcon },
      { path: "/support", label: m.console_support, icon: LifebuoyIcon },
    ],
  },
  {
    label: m.console_group_revenue,
    items: [
      { path: "/invoices", label: m.sub_inv_console, icon: ReceiptPercentIcon },
      { path: "/plans", label: m.prepaid_plans, icon: RectangleStackIcon },
      { path: "/credits", label: m.prepaid_credits, icon: BanknotesIcon },
    ],
  },
  {
    label: m.console_group_launch,
    items: [
      { path: "/activation", label: m.console_nav_activation, icon: CheckBadgeIcon },
      { path: "/regional-checks", label: m.console_nav_regional, icon: MapPinIcon },
    ],
  },
  {
    label: m.console_group_system,
    items: [
      {
        path: "/reconciliation-runs",
        label: m.console_nav_runs,
        icon: ClipboardDocumentCheckIcon,
      },
      { path: "/incidents", label: m.console_incidents, icon: ShieldExclamationIcon },
      { path: "/features", label: m.console_flags, icon: AdjustmentsHorizontalIcon },
      { path: "/audit", label: m.console_audit, icon: FingerPrintIcon },
    ],
  },
] as const;

export type NavPath = (typeof navigation)[number]["items"][number]["path"];

/** The menu entry a page belongs to: a foundation's own page keeps "Yayasan" lit. */
export function entryOf(pathname: string) {
  for (const group of navigation)
    for (const item of group.items)
      if (item.path === "/" ? pathname === "/" : pathname.startsWith(item.path))
        return { group, item };
  return undefined;
}
