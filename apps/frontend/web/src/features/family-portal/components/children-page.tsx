import type { MyChild } from "@cendekia/api-client/access";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { Tag } from "@cendekia/ui/components/tag";
import { CaretLeftIcon, CaretRightIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import type { ComponentType } from "react";

import { myChildrenQuery } from "~/api/my-children";
import { portalHome } from "~/lib/portal-paths";

import { childAttendanceQuery } from "../hooks/child-api";
import { ChildPage } from "./child-page";

/** The guardian's children across every school that let them in, or one of them. An only child needs no choosing. */
export function ChildrenPage({
  childId,
  bills,
}: {
  childId?: string;
  bills?: ComponentType<{ child: string }>;
}) {
  const children = useQuery(myChildrenQuery);
  if (children.isError) return <ErrorState onRetry={() => void children.refetch()} />;
  if (children.isPending)
    return (
      <div className="flex flex-col gap-4">
        <Skeleton className="h-14 rounded-xl" />
        <Skeleton className="h-48 rounded-xl" />
      </div>
    );
  const only = children.data.length === 1 ? children.data[0] : undefined;
  const child = childId ? children.data.find(({ id }) => id === childId) : only;
  if (child)
    return (
      <>
        {!only && <BackToAll />}
        <ChildPage bills={bills} key={child.id} child={child} />
      </>
    );
  if (children.data.length === 0 || childId)
    return (
      <>
        {children.data.length > 0 && <BackToAll />}
        <Card>
          {/* No reason: it can concern the other parent (0036 UX-004). */}
          <EmptyState title={m.my_children_none()} description={m.my_children_ask()} />
        </Card>
      </>
    );
  return (
    <Card>
      <ul className="divide-y">
        {children.data.map((item) => (
          <li key={item.id}>
            <ChildRow child={item} />
          </li>
        ))}
      </ul>
    </Card>
  );
}

function ChildRow({ child }: { child: MyChild }) {
  const { data, isError } = useQuery(childAttendanceQuery(child.id));
  const unexplained = !isError && !!data && "unexplained" in data && data.unexplained.length > 0;
  return (
    <Link
      to="/my-children/$childId"
      params={{ childId: child.id }}
      className="flex items-center gap-2 px-4 py-3 outline-none hover:bg-subtle focus-visible:bg-subtle focus-visible:shadow-focus sm:gap-3 sm:px-5"
    >
      <Avatar name={child.fullName} aria-hidden />
      <span className="min-w-0 flex-1">
        <span className="block font-medium wrap-anywhere">{child.fullName}</span>
        <span className="mt-1 flex flex-col gap-1 sm:flex-row sm:items-center sm:gap-2">
          <span className="text-sm wrap-anywhere text-muted-foreground">{child.unitName}</span>
          <span className="flex min-h-5.5 flex-wrap items-center gap-2">
            {child.className && <Tag>{child.className}</Tag>}
            {unexplained && <Badge tone="danger">{m.absent_short()}</Badge>}
          </span>
        </span>
      </span>
      <CaretRightIcon aria-hidden className="shrink-0 text-muted-foreground" />
    </Link>
  );
}

const BackToAll = () => (
  <Link
    to={portalHome}
    className="mb-2 flex min-h-11 items-center gap-1 self-start rounded-lg text-sm font-medium text-muted-foreground outline-none hover:text-foreground focus-visible:shadow-focus"
  >
    <CaretLeftIcon aria-hidden />
    {m.my_children_all()}
  </Link>
);
