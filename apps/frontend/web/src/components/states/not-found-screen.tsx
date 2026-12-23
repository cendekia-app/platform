import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ArrowLeftIcon } from "@phosphor-icons/react";
import { useRouter } from "@tanstack/react-router";

import { HomeButton } from "./home-button";
import { StatusScreen } from "./status-screen";

/**
 * 404: an address that matches no screen, a page of a module that is off, a page the person's role cannot open, a flow
 * not released for the unit, or another unit's record. One screen for all of them, so none is told apart (spec 0031
 * FR-006).
 */
export function NotFoundScreen() {
  const router = useRouter();
  return (
    <StatusScreen code="404" title={m.not_found()} description={m.status_not_found_description()}>
      <Button onClick={() => router.history.back()}>
        <ArrowLeftIcon aria-hidden />
        {m.status_back()}
      </Button>
      <HomeButton />
    </StatusScreen>
  );
}
