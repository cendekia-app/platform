import type { SystemKey } from "./catalogue";
import type { DeliveryLog } from "./deliveries";
import type { LockReason } from "./locked-systems";
import type { NavigationContext } from "./navigation";

/** A unit (lembaga) the person may open. */
/** A unit the person may open, with the facts its menu row shows when the source knows them (level, pupils). */
export type WorkspaceUnit = {
  id: string;
  name: string;
  level?: string;
  students?: number;
  /** True for the office of the foundation. */
  office?: boolean;
};

/**
 * Where the person may work (spec 0004): the yayasan, the units they may open, and whether they act for the whole
 * foundation (a foundation administrator or superadmin), which lets them switch between the overview and each unit.
 */
export type Workspace = {
  accountId?: string;
  foundation: string | null;
  /** The foundation whose units a board member reads together. */
  foundationId?: string;
  units: readonly WorkspaceUnit[];
  acrossUnits: boolean;
  /** The signed-in person's name, or null when it is not known. */
  person: string | null;
  /** A module the foundation is trying out, shown in the sidebar until the trial ends; null when there is none. */
  trial: Trial | null;
};

/**
 * A plan on trial: its name as sold ("Pembelajaran"), the system it brings, the last day of the trial (ISO date) and
 * how much of it has passed.
 */
type Trial = { plan: string; system: SystemKey; until: string; elapsed: number };

/** What a notice is about, which picks its glyph. */
export type NoticeKind = "money" | "alert" | "academic" | "people" | "calendar" | "message";

/** One entry of the notification bell. `at` is an ISO date and time. */
export type Notice = {
  id: string;
  kind: NoticeKind;
  title: string;
  body: string;
  at: string;
  unread: boolean;
  path?: string;
  nextCursor?: string;
};

/** Work waiting behind a sidebar page, by route: how many items, and whether they are urgent (an orange count). */
export type WorkCounts = Readonly<Record<string, { count: number; urgent?: boolean }>>;

/** What the assistant offers to start with: suggested questions, each with the answer it gives. */
export type AssistantScript = { suggestions: readonly { prompt: string; answer: string }[] };

/**
 * The shell's repository port (spec 0031 BR-003): where the person may work and, for one unit or the foundation
 * overview (null), what the navigation reads (`listUnitEntitlements`, `listUnitFlags`, `getMyAccess`).
 */
export interface ShellRepository {
  getWorkspace(): Promise<Workspace>;
  getContext(unitId: string | null): Promise<NavigationContext>;
  /**
   * What a board member may open across the foundation. Their permissions are the same in every unit, so any of theirs
   * answers; the pages of Yayasan open once a unit is in the overview (spec 0054).
   */
  getFoundationContext?(foundationId: string, unitId: string): Promise<NavigationContext>;
  /** The notices for one unit or the foundation overview (null), newest first. */
  getNotices(unitId: string | null, cursor?: string): Promise<Notice[]>;
  /** Marks every notice of the unit or overview as read. */
  markNoticesRead(unitId: string | null, before?: string): Promise<void>;
  markNoticeRead?(unit: string, id: string): Promise<void>;
  unreadCount?(unit: string): Promise<number>;
  deliveries?: DeliveryLog;
  getAssistant(): Promise<AssistantScript>;
  /** The work waiting on each page of the unit or the foundation overview (null), for the sidebar counts. */
  getCounts(unitId: string | null): Promise<WorkCounts>;
  /**
   * Sends a locked system to whoever opens it: an unbought one to the principal as a proposal, one outside the
   * person's roles to the school admin as an access request. Null while no adapter can deliver it, so the shell
   * never offers a request that goes nowhere.
   */
  requestSystem:
    | ((unitId: string | null, system: SystemKey, reason: LockReason) => Promise<void>)
    | null;
}
