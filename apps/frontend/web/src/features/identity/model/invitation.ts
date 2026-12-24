import { invitationPath } from "~/lib/portal-paths";

/** Strip credentials before the router, telemetry and query client can observe them. */
export function takeInvitation(url: URL, replace: (path: string) => void) {
  const guardian = url.pathname === invitationPath;
  if (!guardian && !["/invitations", "/undangan"].includes(url.pathname)) return null;
  const token =
    url.searchParams.get("token") ?? new URLSearchParams(url.hash.slice(1)).get("token");
  const ticket = url.searchParams.get("__clerk_ticket");
  replace(guardian ? invitationPath : "/invitations");
  if (!token || !/^[\w-]{43}$/.test(token)) return null;
  return { token, ticket, key: crypto.randomUUID() };
}
