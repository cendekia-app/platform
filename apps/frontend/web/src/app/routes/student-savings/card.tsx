import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { StudentCardPage } from "~/features/family";
import { shellQueryKey } from "~/features/shell";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function StudentCardRoute() {
  const [unit] = useActiveUnit();
  const { shell } = useRepositories();
  const { data } = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
    enabled: import.meta.env.VITE_API_MOCK === "true",
  });
  const activeUnitName = data?.units.find((item) => item.id === unit)?.name ?? null;

  return (
    <StudentCardPage key={`${unit ?? "none"}:${activeUnitName ?? ""}`} unitName={activeUnitName} />
  );
}

export const Route = createFileRoute("/student-savings/card")({ component: StudentCardRoute });
