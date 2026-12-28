import type { GuardianMessage } from "@cendekia/api-client/communication";
import type { TimeZone } from "@cendekia/i18n";

/** Who reads the conversation on this screen. */
export type Side = GuardianMessage["author"];

/** When the newest message from the other side arrived, in the server's own notation; messages come newest first. */
export const newestFromOther = (messages: readonly GuardianMessage[], side: Side) =>
  messages.find(({ author }) => author !== side)?.reachesAt;

/** A message sent outside service hours still waits for the school to open. */
export const isHeld = ({ reachesAt }: GuardianMessage, at: number) => Date.parse(reachesAt) > at;

/** "Senin, 11 Jan 07.00". */
export const messageTime = (at: string, timeZone: TimeZone) =>
  new Intl.DateTimeFormat("id-ID", {
    weekday: "long",
    day: "numeric",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
    timeZone,
  }).format(new Date(at));
