import type { Announcement } from "@cendekia/api-client/communication";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Notice } from "@cendekia/ui/components/notice";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CopyIcon, ShareNetworkIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog } from "~/components/forms/ask-dialog";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { announcementsApi, keys } from "../hooks/announcements-api";
import { audienceName, readersOf, shareText } from "../model/announcement";

/** One announcement as its readers see it, with what its writer may still do. */
export function AnnouncementSheet({
  unit,
  school,
  id,
  known,
  canWrite,
  onEdit,
  onChanged,
  onClose,
}: {
  unit: string;
  school: string;
  id: string;
  /** The row of the list, shown while the announcement loads. */
  known?: Announcement;
  canWrite: boolean;
  onEdit: (row: Announcement) => void;
  onChanged: (message: string) => void;
  onClose: () => void;
}) {
  const query = useQuery({
    queryKey: keys.one(unit, id),
    queryFn: () => announcementsApi.one(unit, id),
    placeholderData: known,
  });
  const zone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const [asking, ask] = useState<Asking>();
  const row = query.data;
  if (row && asking === "withdraw")
    return (
      <ReasonDialog
        title={m.ann_withdraw_title()}
        about={m.ann_withdraw_about()}
        action={m.ann_withdraw()}
        example={m.ann_withdraw_example()}
        send={(reason) => announcementsApi.withdraw(unit, row, reason)}
        onDone={() => onChanged(m.ann_withdrawn_done())}
        onClose={() => ask(undefined)}
      />
    );
  const writes = canWrite && row?.editable && !query.isPlaceholderData;
  return (
    <>
      <Sheet open onOpenChange={(open) => !open && onClose()}>
        <SheetContent width="lg">
          <SheetHeader>
            <SheetTitle className="wrap-anywhere">{row?.title ?? m.nav_announcements()}</SheetTitle>
            <SheetDescription>{row && byline(row, zone)}</SheetDescription>
          </SheetHeader>
          <SheetBody>
            <ListState query={query} explain={errorMessage}>
              {(data) => (
                <div className="flex flex-col gap-5">
                  {data.status === "withdrawn" && (
                    <Notice tone="warning" title={m.ann_state_withdrawn()}>
                      {data.reason}
                    </Notice>
                  )}
                  <p className="max-w-prose text-base leading-relaxed wrap-anywhere whitespace-pre-line">
                    {data.body}
                  </p>
                  {data.openedBy !== undefined && (
                    <p className="text-sm text-muted-foreground tabular">
                      {m.ann_opened_by({ count: data.openedBy })}
                    </p>
                  )}
                  {data.status === "published" && (
                    <Share text={shareText(data, school)} families={data.audience !== "staff"} />
                  )}
                </div>
              )}
            </ListState>
          </SheetBody>
          {row && writes && (
            <Actions
              draft={row.status === "draft"}
              onEdit={() => onEdit(row)}
              onAsk={(question) => ask(question)}
            />
          )}
        </SheetContent>
      </Sheet>
      {row && asking && (
        <Question
          unit={unit}
          row={row}
          publish={asking === "publish"}
          onChanged={onChanged}
          onClose={() => ask(undefined)}
        />
      )}
    </>
  );
}

/** For whom, by whom and when. */
const byline = (row: Announcement, timeZone: ReturnType<typeof asTimeZone>) =>
  [
    audienceName(row),
    row.authorName,
    formatDateTime(new Date(row.publishedAt ?? row.createdAt), { timeZone }),
  ]
    .filter(Boolean)
    .join(" · ");

type Asking = "publish" | "discard" | "withdraw";

/** What the writer may still do with it. */
function Actions({
  draft,
  onEdit,
  onAsk,
}: {
  draft: boolean;
  onEdit: () => void;
  onAsk: (question: Asking) => void;
}) {
  return (
    <SheetFooter>
      {draft ? (
        <>
          <Button variant="ghost" onClick={() => onAsk("discard")}>
            {m.ann_discard()}
          </Button>
          <Button className="sm:ml-auto" onClick={onEdit}>
            {m.ann_edit()}
          </Button>
          <Button variant="primary" onClick={() => onAsk("publish")}>
            {m.ann_publish()}
          </Button>
        </>
      ) : (
        <Button onClick={() => onAsk("withdraw")}>{m.ann_withdraw()}</Button>
      )}
    </SheetFooter>
  );
}

/** Confirms that a draft goes out, or is thrown away. */
function Question({
  unit,
  row,
  publish,
  onChanged,
  onClose,
}: {
  unit: string;
  row: Announcement;
  publish: boolean;
  onChanged: (message: string) => void;
  onClose: () => void;
}) {
  if (publish)
    return (
      <AskDialog
        title={m.ann_publish_title()}
        about={readersOf(row)}
        action={m.ann_publish()}
        send={() => announcementsApi.publish(unit, row)}
        onDone={() => {
          onClose();
          onChanged(m.ann_published_done());
        }}
        onClose={onClose}
      />
    );
  return (
    <AskDialog
      title={m.ann_discard_title()}
      about={m.ann_discard_about()}
      action={m.ann_discard()}
      send={() => announcementsApi.withdraw(unit, row)}
      onDone={() => onChanged(m.ann_discarded())}
      onClose={onClose}
    />
  );
}

/** Cendekia sends nothing to families yet, so a person passes the text on (spec 0034 UX-002). */
function Share({ text, families }: { text: string; families: boolean }): ReactNode {
  const [plain, showPlain] = useState(false);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(text);
      toast.success(m.ann_copied());
    } catch {
      showPlain(true);
    }
  };
  // A share sheet that is closed again is not a failure.
  const share = () => void navigator.share({ text }).catch(() => undefined);
  return (
    <section className="flex flex-col gap-3 rounded-lg border p-4">
      <p className="text-sm text-muted-foreground">
        {families ? m.ann_share_families() : m.ann_share_staff()}
      </p>
      <div className="flex flex-wrap gap-2">
        <Button onClick={() => void copy()}>
          <CopyIcon aria-hidden />
          {m.ann_copy()}
        </Button>
        {"share" in navigator && (
          <Button onClick={share}>
            <ShareNetworkIcon aria-hidden />
            {m.ann_share()}
          </Button>
        )}
      </div>
      {plain && (
        <output className="block rounded-md bg-muted p-3 text-sm whitespace-pre-line select-all">
          {text}
        </output>
      )}
    </section>
  );
}
