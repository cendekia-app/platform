import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { HandHeartIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { HelpList } from "~/components/display/learning-plan";
import { PickUnit } from "~/components/states/pick-unit";

import { inclusiveApi, keys } from "../hooks/inclusive-api";
import { byClass } from "../model/standing";

/** What a teacher does for the pupils they teach, and nothing of why (0064 FR-009). */
export function AccommodationsPage({ unit }: { unit: string | null }) {
  return unit ? <Helps key={unit} unit={unit} /> : <PickUnit title={m.nav_accommodations()} />;
}

function Helps({ unit }: { unit: string }) {
  const query = useQuery({
    queryKey: keys.helps(unit),
    queryFn: () => inclusiveApi.helps(unit),
    gcTime: 0,
  });
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_accommodations()} />
      <Block>
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            query.data?.items.length === 0 ? (
              <Card>
                <EmptyState title={m.inch_none()} description={m.inch_none_hint()} />
              </Card>
            ) : undefined
          }
        >
          {({ items }) => (
            <div className="flex flex-col gap-4">
              {byClass(items).map(([className, pupils]) => (
                <Card key={className}>
                  <CardHeader icon={<HandHeartIcon />} title={className} />
                  <ul className="divide-y px-4 pb-1">
                    {pupils.map(({ studentId, studentName, accommodations }) => (
                      <li key={studentId} className="flex flex-col gap-1.5 py-3">
                        <h3 className="font-medium">{studentName}</h3>
                        <HelpList items={accommodations} />
                      </li>
                    ))}
                  </ul>
                </Card>
              ))}
            </div>
          )}
        </ListState>
      </Block>
    </Page>
  );
}
