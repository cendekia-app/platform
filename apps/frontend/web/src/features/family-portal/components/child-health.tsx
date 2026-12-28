import type { HealthVisit } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { FirstAidKitIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { momentText } from "~/lib/boarding-leave";
import { outcomeLine } from "~/lib/health-visit";

import { childHealthQuery } from "../hooks/child-api";
import { PartCard } from "./part-card";

const recentVisits = 3;

/** What the school's health post did for the child (0063 FR-017). Without a visit there is no card. */
export function ChildHealth({ child }: { child: string }) {
  const [all, showAll] = useState(false);
  const query = useQuery(childHealthQuery(child));
  return (
    <PartCard title={m.hpo_title()} icon={<FirstAidKitIcon />} query={query} only>
      {({ items }) => (
        <>
          <ul className="divide-y divide-border">
            {(all ? items : items.slice(0, recentVisits)).map((visit) => (
              <Visit key={visit.id} visit={visit} />
            ))}
          </ul>
          {!all && items.length > recentVisits && (
            <Button className="mt-3 min-h-11" onClick={() => showAll(true)}>
              {m.deposit_more()}
            </Button>
          )}
        </>
      )}
    </PartCard>
  );
}

function Visit({ visit }: { visit: HealthVisit }) {
  return (
    <li className="flex flex-col gap-0.5 py-2.5 wrap-anywhere">
      <span className="text-sm text-muted-foreground tabular">{momentText(visit.visitedAt)}</span>
      <span className="font-medium">{visit.complaint}</span>
      <span>{visit.care}</span>
      {visit.medicine && (
        <span>
          {m.hpo_medicine()}: {visit.medicine}
        </span>
      )}
      <span>{outcomeLine(visit)}</span>
    </li>
  );
}
