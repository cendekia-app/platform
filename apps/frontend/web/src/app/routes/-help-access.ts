import { m } from "@cendekia/i18n/messages";
import { useRouter } from "@tanstack/react-router";
import { parseAsString, useQueryState } from "nuqs";

import { originOf } from "~/features/help";
import {
  pageLabel,
  useAccountIdentity,
  useIsReleased,
  useReadPermission,
  useScopeUnit,
} from "~/features/shell";

const labelOf = (route: string) => (route === "/" ? m.nav_home : pageLabel(route));
const nameOf = (route: string) => labelOf(route)?.();

/** What both help pages need: the unit, the page the person came from, and what they may do here. */
export function useHelpAccess() {
  const [from] = useQueryState("from", parseAsString);
  const { accountId = "", roles } = useAccountIdentity();
  const router = useRouter();
  const released = useIsReleased("billing.support_questions");
  const mayAsk = useReadPermission("billing.support_question.create");
  return {
    unit: useScopeUnit(),
    account: accountId,
    roles,
    origin: originOf(from, labelOf),
    canRead: useReadPermission("billing.support_question.read"),
    canAsk: released && mayAsk,
    nameOf,
    onBack: (href: string) => router.history.push(href),
  };
}
