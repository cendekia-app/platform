import {
  createPrivacyNotice,
  listPrivacyNotices,
  type PrivacyNotice,
} from "@cendekia/api-client/privacy";
import {
  createPrivacyNoticeBodyBodyMax,
  createPrivacyNoticeBodyBodyMin,
  createPrivacyNoticeBodyTitleMax,
  createPrivacyNoticeBodyTitleMin,
} from "@cendekia/contracts/privacy";
import { formatDate, formatDateTime, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog, text } from "~/components/form-dialog";
import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { ok, readOptions, writeOptions } from "~/lib/console-api";
import { usePages } from "~/lib/use-pages";

import { noticeStates, type NoticeState } from "../model";

const states: Record<NoticeState, { label: () => string; tone: "success" | "info" | "neutral" }> = {
  current: { label: m.console_notice_current, tone: "success" },
  next: { label: m.console_notice_next, tone: "info" },
  past: { label: m.console_notice_past, tone: "neutral" },
};

/** Every version of the notice. A new one starts from the last, since most changes touch one paragraph. */
export function Notices({ foundation }: { foundation: string }) {
  const [writing, setWriting] = useState(false);
  const [open, setOpen] = useState<PrivacyNotice>();
  const [today] = useState(() => formatIsoDate(new Date()));
  const pages = usePages<PrivacyNotice>(["privacy-notices", foundation], (cursor) =>
    ok(listPrivacyNotices(foundation, { cursor, limit: 50 }, readOptions)),
  );
  const stateOf = noticeStates(pages.items, today);
  return (
    <>
      <RecordList<PrivacyNotice>
        title={m.console_notices()}
        actions={
          !pages.error &&
          !pages.loading && (
            <Button variant="primary" onClick={() => setWriting(true)}>
              {m.console_notice_new()}
            </Button>
          )
        }
        pages={pages}
        columns={[
          { label: m.console_notice_title(), main: true },
          { label: m.console_notice_from(), width: "w-36", hide: "@xl" },
          { label: m.console_status(), width: "w-28", strong: true },
        ]}
        row={(notice) => {
          const state = states[stateOf.get(notice.id) ?? "past"];
          return {
            key: notice.id,
            onClick: () => setOpen(notice),
            cells: [
              <TwoLine
                key="title"
                title={notice.title}
                note={m.console_notice_version({ version: notice.version })}
              />,
              formatDate(new Date(notice.effectiveFrom)),
              <Badge key="state" tone={state.tone}>
                {state.label()}
              </Badge>,
            ],
          };
        }}
        empty={{ title: m.console_notices_none(), description: m.console_notices_none_next() }}
      />
      {writing && (
        <NoticeForm
          foundation={foundation}
          last={pages.items[0]}
          today={today}
          onClose={() => setWriting(false)}
        />
      )}
      {open && <NoticeSheet notice={open} onClose={() => setOpen(undefined)} />}
    </>
  );
}

function NoticeForm({
  foundation,
  last,
  today,
  onClose,
}: {
  foundation: string;
  last?: PrivacyNotice;
  today: string;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.console_notice_new()}
      description={m.console_notice_new_hint()}
      submit={m.console_notice_publish()}
      saved={m.console_notice_saved()}
      confirm={(form) =>
        m.console_notice_confirm({ date: formatDate(new Date(text(form, "from") ?? today)) })
      }
      onClose={onClose}
      send={(form, key) =>
        createPrivacyNotice(
          foundation,
          {
            title: text(form, "title") ?? "",
            body: (text(form, "body") ?? "").replaceAll("\r\n", "\n"),
            effectiveFrom: text(form, "from") ?? "",
          },
          writeOptions(key),
        )
      }
    >
      {(errors) => (
        <>
          <Field label={m.console_notice_title()} error={errors.title}>
            <Input
              name="title"
              required
              minLength={createPrivacyNoticeBodyTitleMin}
              maxLength={createPrivacyNoticeBodyTitleMax}
              defaultValue={last?.title}
            />
          </Field>
          <Field label={m.console_notice_from()} error={errors.from}>
            <DatePicker name="from" required min={today} defaultValue={today} />
          </Field>
          <Field
            label={m.console_notice_body()}
            hint={m.console_notice_body_hint()}
            error={errors.body}
          >
            <Textarea
              name="body"
              required
              rows={16}
              minLength={createPrivacyNoticeBodyBodyMin}
              maxLength={createPrivacyNoticeBodyBodyMax}
              defaultValue={last?.body}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

function NoticeSheet({ notice, onClose }: { notice: PrivacyNotice; onClose: () => void }) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{notice.title}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-5">
          <FactGrid
            className="@lg:grid-cols-1"
            items={[
              {
                label: m.console_notices(),
                value: m.console_notice_version({ version: notice.version }),
              },
              {
                label: m.console_notice_from(),
                value: formatDate(new Date(notice.effectiveFrom)),
              },
              {
                label: m.console_notice_saved(),
                value: `${formatDateTime(new Date(notice.publishedAt))} WIB`,
              },
            ]}
          />
          <p className="text-sm leading-relaxed wrap-anywhere whitespace-pre-line">{notice.body}</p>
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}
