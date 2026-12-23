import { ApiError } from "@cendekia/api-client";
import {
  listReconciliationRuns,
  type ListReconciliationRunsParams,
} from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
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
    <>
      <h1 className="text-2xl font-semibold">{m.runs_title()}</h1>
      <form
        className="grid gap-3 sm:grid-cols-[1fr_12rem_auto] sm:items-end"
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
        <Field label={m.runs_unit()}>
          <Input
            name="unitId"
            maxLength={36}
            pattern="[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}"
          />
        </Field>
        <Field label={m.runs_status()}>
          <Select
            name="status"
            defaultValue="all"
            options={[
              { value: "all", label: m.runs_all() },
              ...Object.entries(outcomes).map(([value, label]) => ({ value, label: label() })),
            ]}
          />
        </Field>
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
        <div className="grid gap-3">
          {query.data.items.map((run) => (
            <Run key={run.id} run={run} />
          ))}
        </div>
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
    </>
  );
}
