import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

/**
 * A link to any page the menu lists, through the catch-all route like the sidebar's links, keeping the scope in the
 * URL: a built page opens its own route, one not built yet opens the page that says so.
 */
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
  return (
    <Link to="/$" params={{ _splat: route.slice(1) }} search className={className}>
      {children}
    </Link>
  );
}
