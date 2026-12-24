import type { Graduate, Graduation } from "@cendekia/api-client/administration";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Select } from "@cendekia/ui/components/select";
import { ChecksIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { useMediaQuery } from "~/hooks/use-media-query";

import type { Entry } from "../hooks/use-graduate-drafts";
import { decisionOf } from "../model/marks";
import { GraduateSheet } from "./graduate-sheet";
import { MarksList, MarksTable } from "./marks-table";

const everybody = "all";

/** The pupils of one class at a time, with their decisions and marks. */
export function MarksCard({
  g,
  entry,
  editable,
  onComplete,
}: {
  g: Graduation;
  entry: Entry;
  editable: boolean;
  onComplete?: (one: Graduate) => void;
}) {
  const wide = useMediaQuery("(min-width: 768px)");
  const names = [...new Set(g.pupils.map(({ pupil }) => pupil.className))];
  const [asked, ask] = useState(names[0]);
  const [index, open] = useState<number>();
  if (!g.pupils.length)
    return (
      <Card>
        <EmptyState title={m.ofc_no_pupils()} description={m.ofc_no_pupils_hint()} />
      </Card>
    );
  const className = asked === everybody || names.includes(asked ?? "") ? asked : names[0];
  const pupils = g.pupils.filter(
    ({ pupil }) => className === everybody || pupil.className === className,
  );
  const undecided = pupils.filter(
    (one) => decisionOf(one, entry.drafts[one.pupil.id]) === undefined,
  );
  const shared = { subjects: g.subjects, pupils, entry, editable, onComplete };
  return (
    <Card>
      {(names.length > 1 || (editable && undecided.length > 0)) && (
        <div className="flex flex-wrap items-center gap-2 border-b px-4 py-3">
          {names.length > 1 && (
            <Select
              aria-label={m.pupil_class()}
              className="w-44"
              value={className ?? ""}
              onValueChange={ask}
              options={[
                ...names.map((name) => ({ value: name, label: name || m.ofc_no_class() })),
                { value: everybody, label: m.ofc_all_classes() },
              ].filter(({ value }) => value)}
            />
          )}
          {editable && undecided.length > 0 && (
            <Button className="sm:ml-auto" onClick={() => entry.graduateRest(pupils)}>
              <ChecksIcon aria-hidden />
              {m.ofc_graduate_rest({ count: formatNumber(undecided.length) })}
            </Button>
          )}
        </div>
      )}
      {wide ? <MarksTable {...shared} /> : <MarksList {...shared} onOpen={open} />}
      {!wide && index !== undefined && (
        <GraduateSheet {...shared} index={index} onGo={open} onClose={() => open(undefined)} />
      )}
    </Card>
  );
}
