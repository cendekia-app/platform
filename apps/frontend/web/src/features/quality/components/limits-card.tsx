import type { Grant } from "@cendekia/api-client/quality";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { Notice } from "@cendekia/ui/components/notice";
import { Progress } from "@cendekia/ui/components/progress";
import { cn } from "@cendekia/ui/lib/utils";
import { ScalesIcon } from "@phosphor-icons/react";

import { limitText } from "../model/grant";

/** The limits of the regulation as sentences, against the plan or against what was spent. */
export function LimitsCard({ grant, measure }: { grant: Grant; measure: "planned" | "spent" }) {
  if (!grant.source) return <Notice title={m.bos_no_rules()} />;
  if (grant.limits.length === 0) return null;
  const title = measure === "planned" ? m.bos_limits() : m.bos_limits_spent();
  return (
    <Card>
      <CardHeader title={title} icon={<ScalesIcon aria-hidden />} />
      <ul aria-label={title} className="grid gap-5 p-5 @3xl:grid-cols-3">
        {grant.limits.map((limit) => {
          const { name, amount, broken, share, text } = limitText(limit, measure);
          return (
            <li key={limit.use} className="flex min-w-0 flex-col gap-2 text-sm">
              <span className="flex items-baseline justify-between gap-3 font-medium">
                {name}
                <span className="tabular">{formatRupiah(amount)}</span>
              </span>
              <Progress value={share} tone={broken ? "warning" : "success"} aria-label={name} />
              <span className={cn(broken ? "text-warning-ink" : "text-muted-foreground")}>
                {text}
              </span>
            </li>
          );
        })}
      </ul>
      <CardFooter>
        <p className="text-sm text-muted-foreground">
          {m.bos_limits_source({ source: grant.source })}
          {grant.reason && ` ${m.bos_reason_kept({ reason: grant.reason })}`}
        </p>
      </CardFooter>
    </Card>
  );
}
