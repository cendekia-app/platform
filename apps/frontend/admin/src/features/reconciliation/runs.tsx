import { ApiError } from "@cendekia/api-client";
import {
  listReconciliationRuns,
  type ListReconciliationRunsParams,
} from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Run, outcomes } from "./run-details";

function refusal(error: Error) {
  if (error instanceof ApiError) {
    if (error.status === 403 || error.status === 401) return m.runs_forbidden();
    if (error.type?.endsWith("amount-out-of-range")) return m.runs_range();
  }
  return m.ledger_error();
}

export function RunsPage() {
  const [params, setParams] = useState<ListReconciliationRunsParams>({});
  const query = useQuery({
    queryKey: ["console-reconciliation", params],
    gcTime: 0,
    retry: false,
    queryFn: async ({ signal }) => {
      const response = await listReconciliationRuns(params, {
        signal,
        cache: "no-store",
        redirect: "error",
      });
      if (response.status !== 200) throw new Error("Unexpected reconciliation response");
      return response.data;
    },
  });
  return (
    <main className="mx-auto grid max-w-4xl gap-4 p-4 sm:p-6">
      <a className="text-sm underline" href="/">
        {m.console_title()}
      </a>
      <h1 className="text-2xl font-semibold">{m.runs_title()}</h1>
      <form
        className="grid gap-3 sm:grid-cols-[1fr_auto_auto] sm:items-end"
        onSubmit={(e) => {
          e.preventDefault();
          const fields = new FormData(e.currentTarget);
          const rawUnit = fields.get("unitId");
          const unitId = typeof rawUnit === "string" ? rawUnit.trim() : "";
          const status = fields.get("status");
          const filters: ListReconciliationRunsParams = {};
          if (unitId) filters.unitId = unitId;
          if (status === "ok" || status === "difference" || status === "failed")
            filters.status = status;
          setParams(filters);
        }}
      >
        <label className="grid gap-1 text-sm">
          {m.runs_unit()}
          <Input
            name="unitId"
            maxLength={36}
            pattern="[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}"
          />
        </label>
        <label className="grid gap-1 text-sm">
          {m.runs_status()}
          <select className="min-h-11 rounded-lg border bg-background px-3" name="status">
            <option value="">{m.runs_all()}</option>
            {Object.entries(outcomes).map(([value, label]) => (
              <option key={value} value={value}>
                {label()}
              </option>
            ))}
          </select>
        </label>
        <Button type="submit">{m.runs_search()}</Button>
      </form>
      {query.isPending ? (
        <output>{m.ledger_loading()}</output>
      ) : query.isError ? (
        <div role="alert">
          {refusal(query.error)}{" "}
          <Button onClick={() => void query.refetch()}>{m.ledger_retry()}</Button>
        </div>
      ) : query.data.items.length ? (
        query.data.items.map((run) => <Run key={run.id} run={run} />)
      ) : (
        <output>{m.runs_empty()}</output>
      )}
      <div className="flex flex-wrap gap-2">
        {params.cursor && (
          <Button
            onClick={() => {
              const first = { ...params };
              delete first.cursor;
              setParams(first);
            }}
          >
            {m.runs_first()}
          </Button>
        )}
        {!query.isError && query.data?.nextCursor && (
          <Button onClick={() => setParams({ ...params, cursor: query.data.nextCursor })}>
            {m.runs_next()}
          </Button>
        )}
      </div>
    </main>
  );
}
