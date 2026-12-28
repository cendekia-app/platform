import { useRouter } from "@tanstack/react-router";

/** Resolve catalogue paths against the mounted router. Upcoming pages share the catch-all. */
export function usePageDestination() {
  const { routesByPath } = useRouter();
  function implemented(
    path: string,
  ): path is Exclude<keyof typeof routesByPath, `${string}$${string}`> {
    return !path.includes("$") && Object.hasOwn(routesByPath, path);
  }
  return (path: string) =>
    implemented(path)
      ? ({ to: path, search: true } as const)
      : ({ to: "/$", params: { _splat: path.slice(1) }, search: true } as const);
}
