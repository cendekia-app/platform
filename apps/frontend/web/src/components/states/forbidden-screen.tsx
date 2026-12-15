import { m } from "@cendekia/i18n/messages";

import { HomeButton } from "./home-button";
import { StatusScreen } from "./status-screen";

type ForbiddenScreenProps =
  | { reason: "forbidden" }
  /** `title` is the problem's title when a refused call brought one (spec 0006 UX-003). */
  | { reason: "module-not-active"; title?: string };

/** 403: a page the person's role cannot open, or a page of a module that is off for the unit (spec 0031 FR-006). */
export function ForbiddenScreen(props: ForbiddenScreenProps) {
  const off = props.reason === "module-not-active";
  return (
    <StatusScreen
      code="403"
      title={off ? (props.title ?? m.status_module_not_active_title()) : m.status_forbidden_title()}
      description={
        off ? m.status_module_not_active_description() : m.status_forbidden_description()
      }
    >
      <HomeButton />
    </StatusScreen>
  );
}
