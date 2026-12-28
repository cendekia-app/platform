import type { ExamSitting } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { UsersIcon } from "@phosphor-icons/react";

import { alike, canCompare } from "../model/similarity";

/** Pairs of pupils with the same mistakes. It never leaves this page, so nobody is judged by it alone. */
export function AlikeView({ sitting }: { sitting: ExamSitting }) {
  const pairs = alike(sitting);
  return (
    <Card>
      <CardHeader title={m.exm_alike()} />
      <CardBody>
        <p className="text-sm text-muted-foreground">{m.exm_alike_about()}</p>
      </CardBody>
      {pairs.length ? (
        <DataList
          columns={[
            { label: m.exm_alike_pair(), main: true },
            { label: m.exm_alike_same(), width: "w-44", align: "right" },
          ]}
          rows={pairs.map(({ pupils, same, bothWrong }) => ({
            key: pupils.join(" "),
            cells: [
              m.exm_alike_names({ first: pupils[0], second: pupils[1] }),
              m.exm_alike_of({ same: formatNumber(same), total: formatNumber(bothWrong) }),
            ],
          }))}
        />
      ) : (
        <EmptyState
          icon={<UsersIcon />}
          title={canCompare(sitting) ? m.exm_alike_none() : m.exm_alike_few()}
          description={canCompare(sitting) ? undefined : m.exm_alike_few_about()}
        />
      )}
    </Card>
  );
}
