import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ArrowClockwiseIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { type ErrorComponentProps, useRouter } from "@tanstack/react-router";
import { useEffect } from "react";

import { refusalOf } from "~/api/errors";
import { shellQueryKey } from "~/features/shell";
import { reporter } from "~/lib/reporter";

import { ForbiddenScreen } from "./forbidden-screen";
import { HomeButton } from "./home-button";
import { NotFoundScreen } from "./not-found-screen";
import { StatusScreen } from "./status-screen";

/**
 * A route that fails to load or render. A refusal shows its status screen; a module that turned off also reloads the
 * navigation, so it redraws without the module (spec 0006 UX-003). Anything else is a crash: reported once, then the
 * 500 screen with a retry that reloads the route's data.
 */
export function RouteError({ error, reset }: ErrorComponentProps) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const refusal = refusalOf(error);
  useEffect(() => {
    if (refusal === "crash") reporter.capture(error, { source: "RouteError" });
    if (refusal === "module-not-active")
      void queryClient.invalidateQueries({ queryKey: shellQueryKey });
  }, [error, refusal, queryClient]);

  if (refusal === "not-found") return <NotFoundScreen />;
  if (refusal === "forbidden") return <ForbiddenScreen reason="forbidden" />;
  if (refusal === "module-not-active" && error instanceof ApiError)
    return <ForbiddenScreen reason="module-not-active" title={error.title} />;
  return (
    <StatusScreen code="500" title={m.error_title()} description={m.status_crash_description()}>
      <HomeButton variant="secondary" />
      <Button
        variant="primary"
        onClick={() => {
          reset();
          void router.invalidate();
        }}
      >
        <ArrowClockwiseIcon aria-hidden />
        {m.error_retry()}
      </Button>
    </StatusScreen>
  );
}
