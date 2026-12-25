import { ApiError } from "@cendekia/api-client";
import { getMyAccess } from "@cendekia/api-client/access";
import { getFoundationAdmissions } from "@cendekia/api-client/admission";
import { getMyAccount } from "@cendekia/api-client/auth";
import { listFoundationInvoices } from "@cendekia/api-client/billing";
import { getFoundationGovernance, getFoundationOverview } from "@cendekia/api-client/consolidation";
import { listUnitEntitlements, listUnitFlags } from "@cendekia/api-client/entitlement";
import {
  countUnreadNotifications,
  listNotifications,
  readNotification,
  readAllNotifications,
  listEmailDeliveries,
  retryEmailDelivery,
} from "@cendekia/api-client/notify";
import { listMyUnits } from "@cendekia/api-client/org";
import { getStaff } from "@cendekia/api-client/people";
import { levelInfo } from "@cendekia/core/organization";

import { allPages } from "~/api/all-pages";

import type { NavigationContext } from "../model/navigation";
import type { ShellRepository } from "../model/shell-repository";

const emptyContext: NavigationContext = {
  entitlements: [],
  flags: [],
  access: { roles: [], readOnly: true, permissions: [] },
};

const scoped = (unit: string) => ({ headers: { "X-Unit-ID": unit } });

const emptyWorkspace = {
  foundation: null,
  units: [],
  acrossUnits: false,
  person: null,
  trial: null,
};

export const shellApi: ShellRepository = {
  getWorkspace: () => authenticatedShell.getWorkspace().catch(() => emptyWorkspace),
  async getContext(unit) {
    if (!unit) return emptyContext;
    const options = scoped(unit);
    const access = await getMyAccess(options);
    if (access.status !== 200 || access.data.unitId !== unit) throw new Error("Access unavailable");
    const entitlements = await allPages(async (cursor) => {
      const result = await listUnitEntitlements({ limit: 100, cursor }, options);
      if (result.status !== 200) throw new Error("Entitlements unavailable");
      return result.data;
    });
    const flags = await allPages(async (cursor) => {
      const result = await listUnitFlags({ limit: 100, cursor }, options);
      if (result.status !== 200) throw new Error("Flags unavailable");
      return result.data;
    }).catch((error: unknown) => {
      // Until the flags endpoint ships, every gated flow stays closed.
      if (error instanceof ApiError && error.status === 501) return [];
      throw error;
    });
    const core = entitlements.find((e) => e.module === "core");
    return {
      entitlements,
      flags,
      access: { ...access.data, readOnly: access.data.readOnly || core?.state !== "active" },
    };
  },
  async getFoundationContext(foundation, unit) {
    const headers = { "X-Foundation-ID": foundation };
    // A refusal means that no unit has the module.
    const orNone = (error: unknown) => {
      if (error instanceof ApiError && error.status < 500) return null;
      throw error;
    };
    const [access, overview, governance, invoices, admissions] = await Promise.all([
      getMyAccess(scoped(unit)),
      getFoundationOverview({ headers }).catch(orNone),
      // One part of the view must not close the rest of it.
      getFoundationGovernance({ headers }).catch(() => null),
      listFoundationInvoices({ limit: 1 }, { headers }).catch(() => null),
      getFoundationAdmissions({ headers }).catch(() => null),
    ]);
    if (access.status !== 200) throw new Error("Access unavailable");
    const shown = overview?.status === 200 && overview.data.units.length > 0;
    const governed =
      governance?.status === 200 &&
      !!(governance.data.profile ?? governance.data.policies[0] ?? governance.data.audits[0]);
    const admits = admissions?.status === 200 && admissions.data.schools.length > 0;
    return {
      entitlements: [
        ...(shown ? [{ module: "consolidation", state: "active" as const }] : []),
        ...(admits ? [{ module: "admission", state: "active" as const }] : []),
      ],
      flags: [
        { key: "consolidation.foundation", enabled: shown },
        { key: "admission.central", enabled: admits },
        { key: "consolidation.governance", enabled: shown && governed },
        {
          key: "billing.subscription_invoices",
          enabled: invoices?.status === 200 && invoices.data.items.length > 0,
        },
      ],
      access: { ...access.data, readOnly: true },
    };
  },
  async getNotices(unit, cursor) {
    if (!unit) return [];
    const result = await listNotifications({ limit: 50, cursor }, scoped(unit));
    if (result.status !== 200) throw new Error("Inbox unavailable");
    return result.data.items.map((item, index) => ({
      id: item.id,
      kind: "message" as const,
      title: item.title,
      body: item.body,
      at: item.createdAt,
      path: item.linkPath,
      unread: item.status === "unread",
      nextCursor: index === result.data.items.length - 1 ? result.data.nextCursor : undefined,
    }));
  },
  async unreadCount(unit) {
    const result = await countUnreadNotifications(scoped(unit));
    if (result.status !== 200) throw new Error("Inbox count unavailable");
    return result.data.unread;
  },
  async markNoticesRead(unit, before) {
    if (unit && before) await readAllNotifications({ before }, scoped(unit));
  },
  async markNoticeRead(unit, id) {
    await readNotification(id, scoped(unit));
  },
  deliveries: {
    async list(unit, status, cursor) {
      const result = await listEmailDeliveries({ limit: 30, status, cursor }, scoped(unit));
      if (result.status !== 200) throw new Error("Delivery log unavailable");
      const ids = new Set(
        result.data.items.flatMap((item) => (item.recipientStaffId ? [item.recipientStaffId] : [])),
      );
      const names = new Map<string, string>();
      await Promise.all(
        Array.from(ids, async (id) => {
          const staff = await getStaff(id, scoped(unit)).catch(() => null);
          if (staff?.status === 200) names.set(id, staff.data.fullName);
        }),
      );
      return {
        nextCursor: result.data.nextCursor,
        items: result.data.items.map((item) =>
          Object.assign({}, item, { recipient: names.get(item.recipientStaffId ?? "") }),
        ),
      };
    },
    async retry(unit, id, key) {
      await retryEmailDelivery(id, { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } });
    },
  },
  getAssistant: () => Promise.resolve({ suggestions: [] }),
  getCounts: () => Promise.resolve({}),
  // No operation delivers a proposal or an access request yet, so locked systems offer none.
  requestSystem: null,
};

/** The shell of a signed-in session: a failed account read is an error here, not an empty workspace. */
export const authenticatedShell: ShellRepository = {
  ...shellApi,
  async getWorkspace() {
    const me = await getMyAccount();
    if (
      me.status !== 200 ||
      !me.data.linked ||
      !me.data.account ||
      me.data.account.status !== "active" ||
      (me.data.mfa.required && !me.data.mfa.verified)
    )
      throw new Error("Account unavailable");
    const account = me.data.account;
    const memberships = await allPages(async (cursor) => {
      const result = await listMyUnits({ limit: 100, cursor });
      if (result.status !== 200) throw new Error("Workspace unavailable");
      return result.data;
    });
    return {
      accountId: account.id,
      foundation: memberships[0]?.foundationName ?? null,
      foundationId: memberships.find((row) => row.roles.includes("foundation_board"))?.unit
        .foundationId,
      acrossUnits:
        account.kind === "board" &&
        memberships.some((row) => row.roles.includes("foundation_board")),
      units: memberships.map(({ unit }) => ({
        id: unit.id,
        name: unit.name,
        level: levelInfo(unit.level).label,
        ...(unit.level === "office" && { office: true }),
      })),
      person: me.data.displayName ?? null,
      trial: null,
    };
  },
};
