import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { GearSixIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { useRepositories } from "~/providers/repositories";

/** Rule changes keep their own page, where old and new values sit side by side; this says some are waiting there. */
export function PolicyNotice({ unit }: { unit: string }) {
  const { settings } = useRepositories();
  const { data } = useQuery({
    queryKey: ["cash", unit, "policy-proposals"],
    queryFn: async () =>
      (await settings.changes(unit)).filter((change) => change.status === "proposed").length,
  });
  if (!data) return null;
  return (
    <Card className="p-4">
      <div className="flex flex-wrap items-center gap-3">
        <GearSixIcon className="size-5 text-muted-foreground" aria-hidden />
        <p className="min-w-0 flex-1 text-sm font-medium">{m.approval_policies({ count: data })}</p>
        <Button asChild className="pointer-coarse:min-h-11">
          <Link to="/configuration/policies" search={(previous) => previous}>
            {m.approval_policies_open()}
          </Link>
        </Button>
      </div>
    </Card>
  );
}
