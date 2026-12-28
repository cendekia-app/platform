import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

export function useNumbering() {
  const { settings } = useRepositories();
  const [unit] = useActiveUnit();
  const query = useQuery({
    queryKey: ["settings", "numbering", unit],
    queryFn: () => settings.numbering(unit!),
    enabled: Boolean(unit),
  });
  return { unit, settings, query };
}

export function usePolicies(seesNames: boolean) {
  const { settings } = useRepositories();
  const [unit] = useActiveUnit();
  const client = useQueryClient();
  const enabled = Boolean(unit);
  const policies = useQuery({
    queryKey: ["settings", "policies", unit],
    queryFn: () => settings.policies(unit!),
    enabled,
  });
  const changes = useQuery({
    queryKey: ["settings", "changes", unit],
    queryFn: () => settings.changes(unit!),
    enabled,
  });
  // Names are a courtesy: without them the screen still says whether a change is yours.
  const people = useQuery({
    queryKey: ["settings", "people", unit],
    queryFn: () => settings.people(unit!),
    enabled: enabled && seesNames,
    retry: false,
  });
  const refresh = useCallback(
    () =>
      Promise.all([
        client.invalidateQueries({ queryKey: ["settings", "policies", unit] }),
        client.invalidateQueries({ queryKey: ["settings", "changes", unit] }),
      ]),
    [client, unit],
  );
  return { unit, settings, policies, changes, names: people.data ?? {}, refresh };
}
