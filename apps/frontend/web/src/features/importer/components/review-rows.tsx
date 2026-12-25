import type { Import, ImportRow, ListImportRowsOutcome } from "@cendekia/api-client/importer";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckCircleIcon, ListChecksIcon } from "@phosphor-icons/react";
import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { useRepositories } from "~/providers/repositories";

import { sheetText } from "../model/import-text";

type Outcome = ListImportRowsOutcome | "all";
const outcomes: { value: Outcome; label: () => string }[] = [
  { value: "all", label: m.imp_all },
  { value: "error", label: m.imp_error },
  { value: "warning", label: m.imp_warning },
  { value: "excluded", label: m.imp_skip },
];

/** Opens on what needs attention. */
const firstOutcome = (record: Import): Outcome =>
  record.status === "has_errors" ? "error" : record.warningsCount > 0 ? "warning" : "all";

/** The rows of the file. A row that is left out is not saved and does not stop the others. */
export function ReviewRows({
  unit,
  record,
  write,
}: {
  unit: string;
  record: Import;
  write: boolean;
}) {
  const { importer } = useRepositories();
  const [outcome, setOutcome] = useState(() => firstOutcome(record));
  const [sheet, setSheet] = useState<ImportRow["sheet"] | "all">("all");
  const query = useInfiniteQuery({
    queryKey: ["import-rows", unit, record.id, record.version, outcome, sheet],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      importer.rows(
        unit,
        record.id,
        outcome === "all" ? undefined : outcome,
        pageParam,
        sheet === "all" ? undefined : sheet,
      ),
    getNextPageParam: (page) => page.nextCursor,
    select: (data) => data.pages.flatMap((page) => page.items),
    gcTime: 0,
  });
  const toggle = useToggle(unit, record);
  return (
    <Card>
      <CardHeader icon={<ListChecksIcon />} title={m.imp_rows()} />
      <Toolbar
        inset
        className="border-b"
        status={{
          value: outcome,
          onChange: setOutcome,
          options: outcomes.map(({ value, label }) => ({ value, label: label() })),
          label: m.imp_filter(),
        }}
        filters={
          record.counts.length > 1 && (
            <Select
              aria-label={m.imp_kind()}
              className="w-44"
              value={sheet}
              onValueChange={(value) => setSheet(value as typeof sheet)}
              options={[
                { value: "all", label: m.imp_every_kind() },
                ...record.counts.map((c) => ({ value: c.sheet, label: sheetText[c.sheet]() })),
              ]}
            />
          )
        }
      />
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.length === 0 && (
            <EmptyState icon={<CheckCircleIcon />} title={m.imp_no_rows()} />
          )
        }
      >
        {(items) => (
          <DataList
            columns={[{ label: m.imp_row_data(), main: true }, ...(write ? [toggleColumn()] : [])]}
            rows={items.map((row) => ({
              key: `${row.sheet}-${row.rowNumber}`,
              cells: [
                <RowText key="row" row={row} />,
                ...(write
                  ? [
                      <Button
                        key="act"
                        disabled={toggle.isPending}
                        onClick={() => toggle.mutate(row)}
                      >
                        {row.excluded ? m.imp_restore() : m.imp_omit()}
                      </Button>,
                    ]
                  : []),
              ],
            }))}
          />
        )}
      </ListState>
      {query.hasNextPage && (
        <CardFooter>
          <Button loading={query.isFetchingNextPage} onClick={() => void query.fetchNextPage()}>
            {m.imp_more()}
          </Button>
        </CardFooter>
      )}
    </Card>
  );
}

const toggleColumn = () => ({ label: m.imp_action(), width: "w-32", align: "right" as const });

/** The server checks the file again after each change, so its answer replaces what is on the screen. */
function useToggle(unit: string, record: Import) {
  const { importer } = useRepositories();
  const client = useQueryClient();
  const queryKey = ["import", unit, record.id];
  return useMutation({
    mutationFn: (row: ImportRow) => importer.exclude(unit, record, row, !row.excluded),
    onSuccess: (next) => client.setQueryData(queryKey, next),
    onError: () => {
      toast.error(m.imp_changed());
      void client.invalidateQueries({ queryKey });
    },
  });
}

function RowText({ row }: { row: ImportRow }) {
  return (
    <span className={cn("flex min-w-0 flex-col gap-1", row.excluded && "text-muted-foreground")}>
      <span className="wrap-anywhere">{Object.values(row.display).filter(Boolean).join(", ")}</span>
      <span className="text-xs font-normal text-muted-foreground">
        {m.imp_row_of({ kind: sheetText[row.sheet](), n: row.rowNumber })}
      </span>
      {!row.excluded &&
        row.issues.map((issue) => (
          <span
            key={`${issue.column}-${issue.message}`}
            className="text-xs font-normal wrap-anywhere text-warning-ink"
          >
            {issue.column ? `${issue.column}: ${issue.message}` : issue.message}
          </span>
        ))}
    </span>
  );
}
