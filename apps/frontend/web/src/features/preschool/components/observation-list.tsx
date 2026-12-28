import type { Observation } from "@cendekia/api-client/preschool";
import { m } from "@cendekia/i18n/messages";
import { Tags } from "@cendekia/ui/components/tag";
import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { plainDay } from "~/lib/day-text";

import { keys, preschoolApi } from "../hooks/preschool-api";
import { aspectNames } from "../model/aspects";

/** What teachers saw of one child in a semester, newest first. Every reading is logged, so it loads only when shown. */
export function ObservationList({
  unit,
  child,
  semester,
  actions,
}: {
  unit: string;
  child: string;
  semester: string;
  actions?: (observation: Observation) => ReactNode;
}) {
  const query = useQuery({
    queryKey: keys.childGrowth(unit, child, semester),
    queryFn: () => preschoolApi.childGrowth(unit, child, semester),
    gcTime: 0,
  });
  return (
    <ListState
      query={query}
      explain={errorMessage}
      empty={
        query.data?.items.length === 0 ? (
          <p className="text-sm text-muted-foreground">{m.obs_none()}</p>
        ) : undefined
      }
    >
      {({ items }) => (
        <ul className="flex flex-col divide-y divide-border">
          {items.map((observation) => (
            <li key={observation.id} className="flex flex-col gap-2 py-4 text-sm first:pt-0">
              <span className="font-medium">{plainDay(observation.observedOn)}</span>
              <p className="max-w-prose wrap-anywhere whitespace-pre-line">{observation.text}</p>
              <Tags items={aspectNames(observation.aspects)} />
              {!observation.mine && observation.authorName && (
                <p className="text-muted-foreground">
                  {m.obs_by({ name: observation.authorName })}
                </p>
              )}
              {actions?.(observation)}
            </li>
          ))}
        </ul>
      )}
    </ListState>
  );
}
