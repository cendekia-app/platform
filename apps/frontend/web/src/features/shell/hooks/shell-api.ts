import { ApiError } from "@cendekia/api-client";
import { getMyAccess } from "@cendekia/api-client/access";
import { getMyAccount } from "@cendekia/api-client/auth";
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

import { allPages } from "~/api/all-pages";

import type { NavigationContext } from "../model/navigation";
import type { ShellRepository } from "../model/shell-repository";

/**
 * What the API adapter vouches for until the shell's operations are served: only Setoran Kelas, the one module page
 * the app offered before the shell. Before the shell that page always rendered and the backend decided every request
 * (tenant by RLS, entitlement and permission by the API), and it still does. Nothing else opens until the real
 * context arrives, so the shell never shows more than the app showed before.
 */
const pagesBeforeTheShell: NavigationContext = {
  entitlements: [{ module: "finance", state: "active", parts: ["savings"] }],
  flags: [],
  access: {
    roles: [],
    readOnly: false,
    permissions: [{ key: "finance.deposit.create", relation: "all" }],
  },
};

const scoped = (unit: string) => ({ headers: { "X-Unit-ID": unit } });

export const shellApi: ShellRepository = {
  getWorkspace: () =>
    Promise.resolve({ foundation: null, units: [], acrossUnits: false, person: null, trial: null }),
  async getContext(unit) {
    if (!unit) return pagesBeforeTheShell;
    try {
      const response = await getMyAccess({ headers: { "X-Unit-ID": unit } });
      if (response.status !== 200 || response.data.unitId !== unit)
        throw new Error("Unexpected access response");
      const result = await listUnitEntitlements(
        { limit: 100 },
        { headers: { "X-Unit-ID": unit } },
      ).catch(() => null);
      if (result?.status !== 200) return pagesBeforeTheShell;
      return { flags: [], entitlements: result.data.items, access: response.data };
    } catch (error) {
      // The local deposit page predates the access endpoint. Never infer custody grants.
      if (error instanceof ApiError && error.status === 501) return pagesBeforeTheShell;
      throw error;
    }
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

/** Keep the unconfigured local adapter's legacy permissions out of authenticated sessions. */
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
      acrossUnits:
        account.kind === "board" &&
        memberships.some((row) => row.roles.includes("foundation_board")),
      units: memberships.map(({ unit }) => ({
        id: unit.id,
        name: unit.name,
        level: unit.level.toUpperCase(),
      })),
      person: null,
      trial: null,
    };
  },
  async getContext(unit) {
    if (!unit)
      return {
        entitlements: [],
        flags: [],
        access: { roles: [], permissions: [], readOnly: true },
      };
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
};
