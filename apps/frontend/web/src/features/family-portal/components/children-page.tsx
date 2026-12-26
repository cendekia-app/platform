import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { Tags } from "@cendekia/ui/components/tag";
import { useQuery } from "@tanstack/react-query";

import { myChildrenQuery } from "~/api/my-children";

/** The guardian's children across every school that let them in. */
export function ChildrenPage() {
  const children = useQuery(myChildrenQuery);
  if (children.isError) return <ErrorState onRetry={() => void children.refetch()} />;
  if (children.isPending)
    return (
      <div className="grid gap-3 sm:grid-cols-2">
        <Skeleton className="h-20 rounded-xl" />
      </div>
    );
  if (children.data.length === 0)
    return (
      <Card>
        {/* No reason: it can concern the other parent (0036 UX-004). */}
        <EmptyState title={m.my_children_none()} description={m.my_children_ask()} />
      </Card>
    );
  return (
    <ul className="grid gap-3 sm:grid-cols-2">
      {children.data.map((child) => (
        <li key={child.id}>
          <Card>
            <CardBody className="flex-row items-center gap-3 pt-5">
              <Avatar name={child.fullName} size="lg" aria-hidden />
              <div className="min-w-0">
                <h2 className="font-semibold wrap-anywhere">{child.fullName}</h2>
                <Tags items={[child.className, child.unitName]} />
              </div>
            </CardBody>
          </Card>
        </li>
      ))}
    </ul>
  );
}
