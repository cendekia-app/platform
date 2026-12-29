import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { pageDestination, type PagePath } from "~/lib/page-path";

export function RouteLink({
  route,
  className,
  children,
}: {
  route: PagePath;
  className?: string;
  children: ReactNode;
}) {
  return (
    <Link {...pageDestination(route)} className={className}>
      {children}
    </Link>
  );
}
