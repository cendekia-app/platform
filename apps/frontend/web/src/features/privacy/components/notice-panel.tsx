import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ArrowDownTrayIcon } from "@heroicons/react/20/solid";
import { useMutation, useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { noticeQuery } from "../hooks/notice-query";
import { printNotice } from "../hooks/privacy-api";
import { isMissing, isNotOpen } from "../model/requests";
import { NotOpenYet } from "./not-open-yet";

/** The notice in force, word for word as the foundation published it, ready to print for a guardian. */
export function NoticePanel({ unit }: { unit: string }) {
  const query = useQuery(noticeQuery(unit));
  const print = useMutation({ mutationFn: (version: number) => printNotice(unit, version) });
  if (isNotOpen(query.error)) return <NotOpenYet />;
  if (isMissing(query.error))
    return (
      <Card>
        <EmptyState title={m.privacy_notice_none()} description={m.privacy_notice_none_next()} />
      </Card>
    );
  return (
    <Card>
      <ListState query={query} explain={errorMessage}>
        {(notice) => (
          <article className="@container">
            <header className="flex flex-wrap items-center gap-3 border-b px-4 py-3 sm:px-6">
              <div className="min-w-0 flex-1 basis-60">
                <h2 className="font-semibold wrap-anywhere">{notice.title}</h2>
                <p className="text-sm text-muted-foreground">
                  {m.privacy_notice_version({
                    version: notice.version,
                    date: formatDate(new Date(notice.effectiveFrom)),
                  })}
                </p>
              </div>
              <Button loading={print.isPending} onClick={() => print.mutate(notice.version)}>
                <ArrowDownTrayIcon aria-hidden />
                {m.privacy_notice_print()}
              </Button>
            </header>
            <p className="max-w-[70ch] px-4 py-5 leading-relaxed wrap-anywhere whitespace-pre-line sm:px-6">
              {notice.body}
            </p>
          </article>
        )}
      </ListState>
    </Card>
  );
}
