import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";

import { GuardianHomePage } from "~/features/family";
import { shellQueryKey, useHomeContext } from "~/features/shell";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function GuardianHomeRoute() {
  const [unit] = useActiveUnit();
  const { home } = useHomeContext();
  const navigate = useNavigate();
  const { shell } = useRepositories();
  const { data } = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
    enabled: import.meta.env.VITE_API_MOCK === "true",
  });
  const activeUnitName = data?.units.find((item) => item.id === unit)?.name ?? null;

  return (
    <GuardianHomePage
      key={`${unit ?? "none"}:${activeUnitName ?? ""}`}
      unitName={activeUnitName}
      isOn={home?.isOn}
      onNavigate={(route) => {
        void navigate({ to: route as never });
      }}
    />
  );
}

export const Route = createFileRoute("/guardian")({ component: GuardianHomeRoute });
