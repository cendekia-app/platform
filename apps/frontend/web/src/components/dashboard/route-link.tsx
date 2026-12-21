import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { usePageDestination } from "~/hooks";

export function RouteLink({
  route,
  className,
  children,
}: {
  /** A catalogue route, "/attendance/students". */
  route: string;
  className?: string;
  children: ReactNode;
}) {
  const destination = usePageDestination();
  return (
    <Link {...destination(route)} className={className}>
      {children}
    </Link>
  );
}
