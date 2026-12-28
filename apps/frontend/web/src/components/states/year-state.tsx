import type { SchoolYear } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block } from "@cendekia/ui/components/page";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import type { useSchoolYear } from "~/hooks/use-school-year";

/** Shows its content once the school year is known. */
export function YearState({
  years,
  children,
}: {
  years: ReturnType<typeof useSchoolYear>;
  children: (year: SchoolYear) => ReactNode;
}) {
  const { query, year } = years;
  if (year) return children(year);
  return (
    <Block>
      <Card>
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            query.data ? (
              <EmptyState title={m.grd_no_semester()} description={m.grd_no_semester_hint()} />
            ) : undefined
          }
        >
          {() => null}
        </ListState>
      </Card>
    </Block>
  );
}
