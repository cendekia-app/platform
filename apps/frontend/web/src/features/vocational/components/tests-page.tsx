import type { CompetencyTest } from "@cendekia/api-client/vocational";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CertificateIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { shortPlainDay } from "~/lib/day-text";

import { keys, vocationalApi } from "../hooks/vocational-api";
import { testStanding } from "../model/standing";
import { TestPage } from "./test-page";
import { TestSheet } from "./test-sheet";

/** The competency tests of the unit. `uji` is the open one (0066 FR-011). */
export function TestsPage({ unit, canManage }: { unit: string | null; canManage: boolean }) {
  const [test, open] = useQueryState("uji", parseAsString.withOptions({ history: "push" }));
  if (!unit) return <PickUnit title={m.nav_vocational_tests()} />;
  if (test)
    return (
      <TestPage key={test} {...{ unit, canManage, id: test }} onBack={() => void open(null)} />
    );
  return <Tests key={unit} {...{ unit, canManage }} onOpen={(id) => void open(id)} />;
}

const columns: DataColumn[] = [
  { label: m.voc_scheme(), main: true },
  { label: m.voc_test_day(), width: "w-32", hide: "@lg" },
  { label: m.pkl_competent(), width: "w-28", align: "right", hide: "@xl" },
  { label: m.lvo_status(), width: "w-36", align: "right", strong: true },
];

const competentText = ({ judged, competent, students }: CompetencyTest) =>
  judged
    ? m.voc_competent_of({ competent: formatNumber(competent), all: formatNumber(students) })
    : "–";

function Tests({
  unit,
  canManage,
  onOpen,
}: {
  unit: string;
  canManage: boolean;
  onOpen: (id: string) => void;
}) {
  const client = useQueryClient();
  const [adding, add] = useState(false);
  const query = useQuery({ queryKey: keys.tests(unit), queryFn: () => vocationalApi.tests(unit) });
  const empty = query.data?.items.length === 0;
  const plan = canManage && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => add(true)}>
      <PlusIcon aria-hidden />
      {m.voc_test_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.voc_tests_title()} actions={!empty && plan} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<CertificateIcon />}
                  title={m.voc_tests_none()}
                  description={canManage ? m.voc_tests_none_hint() : undefined}
                  action={plan || undefined}
                />
              ) : undefined
            }
          >
            {({ items, today }) => (
              <DataList
                columns={columns}
                rows={items.map((test) => {
                  const { name, tone } = testStanding(test, today);
                  return {
                    key: test.id,
                    onClick: () => onOpen(test.id),
                    cells: [
                      <span key="scheme" className="flex min-w-0 flex-col gap-0.5">
                        {test.scheme}
                        <span className="font-normal text-muted-foreground">{test.body}</span>
                      </span>,
                      shortPlainDay(test.on),
                      competentText(test),
                      <Badge key="standing" tone={tone}>
                        {name()}
                      </Badge>,
                    ],
                  };
                })}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {adding && query.data && (
        <TestSheet
          unit={unit}
          today={query.data.today}
          onSaved={(id) => {
            void client.invalidateQueries({ queryKey: keys.tests(unit) });
            toast.success(m.voc_test_saved());
            onOpen(id);
          }}
          onClose={() => add(false)}
        />
      )}
    </Page>
  );
}
