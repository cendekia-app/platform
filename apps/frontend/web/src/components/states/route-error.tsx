import { type ErrorComponentProps, useRouter } from "@tanstack/react-router";
import { useEffect } from "react";

import { reporter } from "~/lib/reporter";

import { ErrorState } from "./error-state";

/** A route that fails to load or render: reported once, then shown with a retry that reloads its data. */
export function RouteError({ error, reset }: ErrorComponentProps) {
  const router = useRouter();
  useEffect(() => reporter.capture(error, { source: "RouteError" }), [error]);
  return (
    <ErrorState
      onRetry={() => {
        reset();
        void router.invalidate();
      }}
    />
  );
}
