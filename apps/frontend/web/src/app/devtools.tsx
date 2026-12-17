import { ReactQueryDevtools } from "@tanstack/react-query-devtools";
import { TanStackRouterDevtools } from "@tanstack/react-router-devtools";

/**
 * The TanStack Query and Router devtools. Both packages render nothing in a production build, so these panels only
 * show on the dev server; they sit at the bottom corners, apart from the toasts at the top.
 */
export function Devtools() {
  return (
    <>
      <ReactQueryDevtools buttonPosition="bottom-left" />
      <TanStackRouterDevtools position="bottom-right" />
    </>
  );
}
