import type {
  SavingsAccount,
  SavingsMovementList,
  BlockSavingsCardRequestReason,
} from "@cendekia/api-client/finance";

export interface AccountRights {
  treasurer: boolean;
  principal: boolean;
  status: boolean;
  create: boolean;
  issue: boolean;
  block: boolean;
  sheet: boolean;
  passbook: boolean;
}
export type Action = "freeze" | "reopen" | "close" | "issue" | "replace" | "block";

export function allowedActions(a: SavingsAccount, r: AccountRights): Action[] {
  if (!a.version || !a.status || a.status === "closed") return [];
  const actions: Action[] = [];
  if (r.status) actions.push(...statusActions(a, r));
  const active = a.card?.status === "active";
  if (r.treasurer && r.issue && a.status === "active") actions.push(active ? "replace" : "issue");
  if (r.treasurer && r.block && active) actions.push("block");
  return actions;
}

export function sameSnapshot(a: SavingsAccount, b: SavingsAccount) {
  return (
    a.id === b.id &&
    a.studentId === b.studentId &&
    a.version === b.version &&
    a.status === b.status &&
    a.balance === b.balance &&
    a.pendingAmount === b.pendingAmount &&
    a.card?.id === b.card?.id &&
    a.card?.version === b.card?.version &&
    a.card?.status === b.card?.status
  );
}

export interface AccountCommands {
  /** The first active students whose name or number matches, for opening an account. */
  students(search: string, unit?: string): Promise<{ id: string; name: string; nis?: string }[]>;
  create(studentId: string, unit: string | undefined, key: string): Promise<string>;
  applyAction(
    account: SavingsAccount,
    unit: string | undefined,
    command: {
      action: Action;
      key: string;
      reason: string;
      blockReason: BlockSavingsCardRequestReason;
    },
  ): Promise<boolean>;
  sheet(classGroupId: string, unit?: string): Promise<Blob>;
  passbook(accountId: string, from: string, to: string, unit?: string): Promise<Blob>;
  history(accountId: string, cursor?: string, unit?: string): Promise<SavingsMovementList>;
}

function statusActions(a: SavingsAccount, r: AccountRights): Action[] {
  if (a.status === "closed") return [];
  const actions: Action[] = [];
  if (a.status === "frozen" && r.principal) actions.push("reopen");
  if (a.status === "active" && (r.treasurer || r.principal)) actions.push("freeze");
  if (r.treasurer && a.balance === 0 && a.pendingAmount === 0) actions.push("close");
  return actions;
}
