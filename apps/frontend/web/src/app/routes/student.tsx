import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { StudentHomePage } from "~/features/family";
import { shellQueryKey, useHomeContext } from "~/features/shell";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function StudentHomeRoute() {
  const [unit] = useActiveUnit();
  const { home } = useHomeContext();
  const { shell } = useRepositories();
  const { data } = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
    enabled: import.meta.env.VITE_API_MOCK === "true",
  });
  const activeUnitName = data?.units.find((item) => item.id === unit)?.name ?? null;

  return (
    <StudentHomePage
      key={`${unit ?? "none"}:${activeUnitName ?? ""}`}
      unitName={activeUnitName}
      isOn={home?.isOn}
    />
  );
}

export const Route = createFileRoute("/student")({ component: StudentHomeRoute });
