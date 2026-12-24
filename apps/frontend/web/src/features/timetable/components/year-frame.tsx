import type { SchoolYear } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";

import type { useSchoolYear } from "../hooks/timetable-api";

/** A page about one unit asks for a unit first. */
export function PickUnit({ title }: { title: string }) {
  return (
    <Page>
      <PageHeader title={title} />
      <Block>
        <PageMessage>{m.sub_pick_unit()}</PageMessage>
      </Block>
    </Page>
  );
}

export function YearSelect({
  items,
  value,
  disabled,
  onChange,
}: {
  items: readonly SchoolYear[];
  value: string;
  disabled?: boolean;
  onChange: (id: string) => void;
}) {
  return (
    <Select
      aria-label={m.tch_year()}
      className="w-40"
      value={value}
      {...(disabled ? { disabled } : {})}
      onValueChange={onChange}
      options={items.map(({ id, name }) => ({ value: id, label: name }))}
    />
  );
}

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
