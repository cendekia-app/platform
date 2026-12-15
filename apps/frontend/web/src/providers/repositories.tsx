import { createContext, type ReactNode, use } from "react";

import type { Repositories } from "~/api/repositories";

const RepositoriesContext = createContext<Repositories | null>(null);

/** Hands the chosen adapters to every feature below it. */
export function RepositoriesProvider({
  repositories,
  children,
}: {
  repositories: Repositories;
  children: ReactNode;
}) {
  return <RepositoriesContext value={repositories}>{children}</RepositoriesContext>;
}

/** The repository ports, for a feature's hooks: the only way a feature reads or writes data. */
export function useRepositories(): Repositories {
  const repositories = use(RepositoriesContext);
  if (!repositories) throw new Error("useRepositories needs a RepositoriesProvider");
  return repositories;
}
