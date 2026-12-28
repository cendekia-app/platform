import type {
  ChildHoliday,
  ChildLeave as StayLeave,
  ChildLeaves,
  LeavePlan,
} from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { BedIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { type Fact, Facts } from "~/components/display/fact-list";
import { AskDialog } from "~/components/forms/ask-dialog";
import { BoardingLeaveFields } from "~/components/forms/boarding-leave-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { companyLine, leaveKinds, planOf, standingOf } from "~/lib/boarding-leave";
import { momentText, shortPlainDay } from "~/lib/day-text";

import {
  askStayLeave,
  cancelStayLeave,
  childBedQuery,
  childStayLeavesQuery,
} from "../hooks/child-api";
import { ordinary } from "../model/holidays";
import { ChildHolidays } from "./child-holidays";
import { PartCard, PartNote } from "./part-card";
import { ReaderRow } from "./reader-row";

const recentLeaves = 4;

/** Where the child sleeps, and for a guardian the leaves (0063 FR-017). A student sees the room only. */
export function ChildBoarding({ child, self }: { child: string; self: boolean }) {
  const query = useQuery(childBedQuery(child));
  return (
    <PartCard title={m.brd_title()} icon={<BedIcon />} query={query} only>
      {({ bed, holidays }) => (
        <div className="flex flex-col gap-5">
          <p className="font-medium wrap-anywhere">{m.brd_bed(bed)}</p>
          {self ? (
            holidays.length > 0 && <ChildHolidays child={child} holidays={holidays} />
          ) : (
            <Leaves child={child} holidays={holidays} />
          )}
        </div>
      )}
    </PartCard>
  );
}

function Leaves({ child, holidays }: { child: string; holidays: readonly ChildHoliday[] }) {
  const client = useQueryClient();
  const query = useQuery(childStayLeavesQuery(child));
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: childStayLeavesQuery(child).queryKey });
    toast.success(text);
  };
  return (
    <ListState query={query} explain={errorMessage}>
      {(leaves) =>
        "absent" in leaves ? (
          <PartNote>{leaves.absent}</PartNote>
        ) : (
          <>
            {holidays.length > 0 && (
              <ChildHolidays
                {...{ child, holidays }}
                leaves={leaves.items}
                onSaved={() => settle(m.hol_pickup_saved())}
              />
            )}
            <OrdinaryLeaves {...{ child }} leaves={leaves} onChange={settle} />
          </>
        )
      }
    </ListState>
  );
}

function OrdinaryLeaves({
  child,
  leaves: { items: every, today },
  onChange,
}: {
  child: string;
  leaves: ChildLeaves;
  onChange: (text: string) => void;
}) {
  const [asked, ask] = useState<"new" | StayLeave>();
  const [all, showAll] = useState(false);
  const items = ordinary(every);
  const close = () => ask(undefined);
  const settle = (text: string) => {
    onChange(text);
    close();
  };
  return (
    <section aria-label={m.brd_leaves()}>
      <h3 className="font-medium">{m.brd_leaves()}</h3>
      {items.length === 0 ? (
        <PartNote>{m.brd_none()}</PartNote>
      ) : (
        <ul className="mt-1 divide-y divide-border">
          {(all ? items : items.slice(0, recentLeaves)).map((leave) => (
            <Leave key={leave.id} leave={leave} onCancel={() => ask(leave)} />
          ))}
        </ul>
      )}
      <div className="mt-3 flex flex-wrap gap-2">
        <Button className="min-h-11" onClick={() => ask("new")}>
          {m.brd_ask()}
        </Button>
        {!all && items.length > recentLeaves && (
          <Button className="min-h-11" onClick={() => showAll(true)}>
            {m.deposit_more()}
          </Button>
        )}
      </div>
      {asked === "new" && (
        <AskLeave {...{ child, today }} onSaved={() => settle(m.brd_sent())} onClose={close} />
      )}
      {typeof asked === "object" && (
        <AskDialog
          title={m.brd_cancel_ask()}
          about={m.brd_cancel_about()}
          action={m.brd_cancel()}
          send={() => cancelStayLeave(child, asked.id)}
          onDone={() => settle(m.brd_cancelled())}
          onClose={close}
        />
      )}
    </section>
  );
}

function AskLeave({
  child,
  today,
  onSaved,
  onClose,
}: {
  child: string;
  today: string;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [company, setCompany] = useState<LeavePlan["company"]>("guardian");
  return (
    <FormDialog
      title={m.brd_ask()}
      description={m.brd_ask_hint()}
      submit={m.brd_ask()}
      send={(key, form) => askStayLeave(child, key, planOf(form, company, today))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <BoardingLeaveFields
          today={today}
          errors={errors}
          changed={changed}
          company={company}
          onCompany={setCompany}
        />
      )}
    </FormDialog>
  );
}

const askedBy: Record<StayLeave["askedBy"], () => string> = {
  you: m.brd_by_you,
  guardian: m.brd_by_guardian,
  school: m.brd_by_school,
};

function Leave({ leave, onCancel }: { leave: StayLeave; onCancel: () => void }) {
  const standing = standingOf(leave);
  const unused = leave.state === "asked" || leave.state === "approved";
  const facts: (Fact | false)[] = [
    { label: m.brd_begins(), value: shortPlainDay(leave.begins) },
    { label: m.brd_due(), value: momentText(leave.dueAt) },
    !!leave.wentAt && { label: m.brd_went(), value: momentText(leave.wentAt) },
    !!leave.returnedAt && { label: m.brd_back(), value: momentText(leave.returnedAt) },
    { label: m.brd_reason(), value: leave.reason },
    { label: m.brd_by(), value: askedBy[leave.askedBy]() },
    !!leave.note && { label: m.brd_note(), value: leave.note },
  ];
  return (
    <ReaderRow
      title={leaveKinds[leave.kind]()}
      about={shortPlainDay(leave.begins)}
      subtitle={companyLine(leave)}
      badge={<Badge tone={standing.tone}>{standing.name}</Badge>}
      foot={
        unused && (
          <Button className="pointer-coarse:min-h-11" onClick={onCancel}>
            {m.brd_cancel()}
          </Button>
        )
      }
    >
      <Badge tone={standing.tone}>{standing.name}</Badge>
      <Facts className="mt-3" items={facts.filter((fact): fact is Fact => !!fact)} />
    </ReaderRow>
  );
}
