import { useQuery } from "@tanstack/react-query";

import { useRepositories } from "~/providers/repositories";

export function usePurposes(unit: string | null) {
  const { purposes } = useRepositories();
  return useQuery({
    queryKey: ["cash", unit, "purposes"],
    queryFn: () => purposes.list(unit!),
    enabled: unit !== null,
  });
}
