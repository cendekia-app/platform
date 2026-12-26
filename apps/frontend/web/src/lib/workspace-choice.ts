/** The remembered unit belongs to one school account on this device. */
export function workspaceKey(accountId: string) {
  return "workspace:" + accountId;
}

export function forgetWorkspace(accountId?: string) {
  if (!accountId) return;
  try {
    localStorage.removeItem(workspaceKey(accountId));
  } catch {
    // Blocked storage must not prevent sign-out.
  }
}
