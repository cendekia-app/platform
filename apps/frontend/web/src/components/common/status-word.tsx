import { Badge } from "@cendekia/ui/components/badge";

import { toneOf } from "~/components/dashboard/status-tone";

/** A status word as a badge; its tone comes from `toneOf` so every screen styles status words consistently. */
export function StatusWord({ children }: { children: string }) {
  return <Badge tone={toneOf(children)}>{children}</Badge>;
}
