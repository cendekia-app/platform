import type { ChildLeaveNotices, LeaveNotice } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { EnvelopeSimpleIcon } from "@phosphor-icons/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";

import { cancelLeave, childLeaveQuery, leaveChanged } from "../hooks/child-api";
import { leaveLine } from "../model/wording";
import { LeaveSheet } from "./leave-sheet";
import { PartCard, PartNote } from "./part-card";
import { ReaderRow } from "./reader-row";

const recentNotices = 5;

/** The guardian's own leave notices about the child (0037). */
export function ChildLeave({ child }: { child: string }) {
  const query = useQuery(childLeaveQuery(child));
  return (
    <PartCard title={m.leave_title()} icon={<EnvelopeSimpleIcon />} query={query}>
      {(notices) => <Notices child={child} notices={notices} />}
    </PartCard>
  );
}

function Notices({ child, notices }: { child: string; notices: ChildLeaveNotices }) {
  const [writing, setWriting] = useState(false);
  const [all, showAll] = useState(false);
  const { items, today } = notices;
  return (
    <>
      {items.length === 0 ? (
        <PartNote>{m.leave_none()}</PartNote>
      ) : (
        <ul className="divide-y divide-border">
          {(all ? items : items.slice(0, recentNotices)).map((notice) => (
            <Notice key={notice.id} child={child} notice={notice} />
          ))}
        </ul>
      )}
      <div className="mt-3 flex flex-wrap gap-2">
        <Button className="min-h-11" onClick={() => setWriting(true)}>
          {m.leave_send()}
        </Button>
        {!all && items.length > recentNotices && (
          <Button className="min-h-11" onClick={() => showAll(true)}>
            {m.deposit_more()}
          </Button>
        )}
      </div>
      {writing && (
        <LeaveSheet
          child={child}
          reach={notices}
          days={{ from: today, through: today }}
          onClose={() => setWriting(false)}
        />
      )}
    </>
  );
}

function Notice({ child, notice }: { child: string; notice: LeaveNotice }) {
  const line = leaveLine(notice);
  return (
    <ReaderRow
      title={line}
      about={notice.cancelled ? m.leave_cancelled() : notice.reason}
      subtitle={notice.cancelled ? m.leave_cancelled() : m.leave_title()}
      foot={notice.canCancel && <CancelNotice child={child} id={notice.id} />}
    >
      <p className="wrap-anywhere whitespace-pre-line">{notice.reason}</p>
    </ReaderRow>
  );
}

function CancelNotice({ child, id }: { child: string; id: string }) {
  const client = useQueryClient();
  const cancel = useMutation({
    mutationFn: () => cancelLeave(child, id),
    onSuccess: () => leaveChanged(client, child),
  });
  return (
    <div className="flex w-full flex-col gap-3">
      <p className="text-sm text-muted-foreground">{m.leave_cancel_hint()}</p>
      {cancel.isError && (
        <p role="alert" className="text-sm text-destructive-ink">
          {errorMessage(cancel.error)}
        </p>
      )}
      <Button
        className="self-end pointer-coarse:min-h-11"
        loading={cancel.isPending}
        onClick={() => cancel.mutate()}
      >
        {m.leave_cancel()}
      </Button>
    </div>
  );
}
