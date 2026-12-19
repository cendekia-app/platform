import { useQuery } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";

import type { SettingsRepository } from "../model/settings-repository";

// No generated setting operations yet. Keep the fixtures out of live bundles.
function settingsRepository(): SettingsRepository {
  return import.meta.env.VITE_API_MOCK === "true"
    ? { read: async (unit) => (await import("./demo-settings")).demoRepository.read(unit) }
    : { read: () => Promise.resolve(null) };
}

export function useSettings() {
  const [unit] = useActiveUnit();
  const query = useQuery({
    queryKey: ["settings", unit],
    queryFn: () => settingsRepository().read(unit),
    staleTime: Infinity,
  });
  return { unit, query };
}
