import type { SitePage } from "@cendekia/api-client/communication";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQueryClient } from "@tanstack/react-query";

import { FormError, problemCode } from "~/api/errors";

import { siteApi, siteKey } from "../hooks/site-api";
import { PageState } from "./page-state";
import type { TabProps } from "./site-page";

/** One page as it was last written, with what may still be done to it. */
export function PageSheet({
  unit,
  page,
  can,
  ask,
  hide,
  onEdit,
  onClose,
}: Omit<TabProps, "site" | "onSaved"> & {
  page: SitePage;
  onEdit: () => void;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const { title, body, live, changed, publishedAt } = page;
  const set = (state: "live" | "draft" | "removed") => () =>
    siteApi.setPage(unit, page, state).catch((error: unknown) => {
      if (problemCode(error) !== "version-conflict") throw error;
      void client.invalidateQueries({ queryKey: siteKey(unit) });
      throw new FormError(m.web_page_stale());
    });
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{title}</SheetTitle>
          <SheetDescription asChild>
            <div className="flex flex-wrap items-center gap-2">
              <PageState page={page} />
              {publishedAt && formatDate(new Date(publishedAt))}
              {changed && <span>{m.web_page_changed_about()}</span>}
            </div>
          </SheetDescription>
        </SheetHeader>
        <SheetBody>
          <p className="max-w-prose text-base leading-relaxed wrap-anywhere whitespace-pre-line">
            {body.split(/^## (.*)$/m).map((part, at) =>
              // Every second part is the heading of a section.
              at % 2 ? <strong key={part}>{part}</strong> : part,
            )}
          </p>
        </SheetBody>
        {can.write && (
          <SheetFooter className="flex-wrap">
            {can.publish && (
              <Button
                variant="ghost"
                className="min-h-11"
                onClick={() =>
                  ask({
                    title: m.web_remove_ask({ name: title }),
                    about: m.web_remove_about(),
                    action: m.web_remove(),
                    done: m.web_removed({ name: title }),
                    send: set("removed"),
                  })
                }
              >
                {m.web_remove()}
              </Button>
            )}
            {can.publish && live && (
              <Button
                className="min-h-11"
                onClick={() => hide({ done: m.web_hidden({ name: title }), send: set("draft") })}
              >
                {m.web_hide()}
              </Button>
            )}
            <Button className="min-h-11 sm:ml-auto" onClick={onEdit}>
              {m.web_page_edit()}
            </Button>
            {can.publish && (!live || changed) && (
              <Button
                variant="primary"
                className="min-h-11"
                onClick={() =>
                  ask({
                    title: m.web_show_ask({ name: title }),
                    about: m.web_show_about(),
                    action: m.web_show(),
                    done: m.web_shown({ name: title }),
                    send: set("live"),
                  })
                }
              >
                {m.web_show()}
              </Button>
            )}
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
