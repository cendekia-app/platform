import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SkeletonGroup, Skeleton } from "@cendekia/ui/components/skeleton";
import { useState } from "react";

import { ErrorState } from "~/components/states/error-state";

export function ListState({
  query,
}: {
  query: {
    isError: boolean;
    isPending: boolean;
    hasNextPage: boolean;
    isFetching: boolean;
    refetch: () => Promise<unknown>;
    fetchNextPage: () => Promise<unknown>;
  };
}) {
  if (query.isPending)
    return (
      <SkeletonGroup>
        <Skeleton className="h-20" />
      </SkeletonGroup>
    );
  if (query.isError) return <ErrorState onRetry={() => void query.refetch()} />;
  return query.hasNextPage ? (
    <Button disabled={query.isFetching} onClick={() => void query.fetchNextPage()}>
      {m.kit_page_next()}
    </Button>
  ) : null;
}

export function Confirm({
  label,
  busy,
  reason = false,
  submit,
}: {
  label: string;
  busy: boolean;
  reason?: boolean;
  submit: (reason: string) => void;
}) {
  const [open, setOpen] = useState(false);
  if (!open)
    return (
      <Button disabled={busy} onClick={() => setOpen(true)}>
        {label}
      </Button>
    );
  return (
    <form
      className="grid gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        const field = new FormData(event.currentTarget).get("reason");
        const text = typeof field === "string" ? field.trim() : "";
        if (!reason || text.length >= 10) submit(text);
      }}
    >
      <strong>{label}</strong>
      {reason && (
        <Field label={m.cash_reason()}>
          <Input name="reason" required minLength={10} maxLength={200} disabled={busy} />
        </Field>
      )}
      <div className="flex flex-wrap gap-2">
        <Button variant="primary" type="submit" disabled={busy}>
          {m.entry_confirm()}
        </Button>
        <Button type="button" disabled={busy} onClick={() => setOpen(false)}>
          {m.approvals_action_cancel()}
        </Button>
      </div>
    </form>
  );
}
