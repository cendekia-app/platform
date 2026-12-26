import type { SitePhoto } from "@cendekia/api-client/communication";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ImagesIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { siteApi, siteKey } from "../hooks/site-api";
import { PhotoDialog } from "./photo-dialog";
import type { TabProps } from "./site-page";

/** The photos of the site, each with who can be recognised on it (0072 FR-005). */
export function PhotosTab({ unit, site: { photos }, can, ask, hide, onSaved }: TabProps) {
  // A link to a photo lasts for some minutes, so opening the tab asks for new ones.
  useQuery({
    queryKey: siteKey(unit),
    queryFn: () => siteApi.read(unit),
    refetchOnMount: "always",
  });
  const [adding, add] = useState(false);
  const button = can.write && (
    <Button className="pointer-coarse:min-h-11" onClick={() => add(true)}>
      <PlusIcon aria-hidden />
      {m.web_photo_add()}
    </Button>
  );
  return (
    <Card>
      <CardHeader
        icon={<ImagesIcon />}
        title={m.web_tab_photos()}
        actions={photos.length > 0 && button}
      />
      {photos.length === 0 ? (
        <EmptyState
          title={m.web_photos_none()}
          description={m.web_photos_none_hint()}
          action={button || undefined}
        />
      ) : (
        <ul className="grid gap-x-4 gap-y-6 p-5 pt-2 @md:grid-cols-2 @3xl:grid-cols-3">
          {photos.map((photo) => (
            <PhotoCard key={photo.id} {...{ unit, photo, can, ask, hide }} />
          ))}
        </ul>
      )}
      {adding && (
        <PhotoDialog
          unit={unit}
          onSaved={() => {
            add(false);
            onSaved(m.web_photo_saved());
          }}
          onClose={() => add(false)}
        />
      )}
    </Card>
  );
}

function PhotoCard({
  unit,
  photo: { id, url, caption, live, children },
  can,
  ask,
  hide,
}: Pick<TabProps, "unit" | "can" | "ask" | "hide"> & { photo: SitePhoto }) {
  const set = (state: "live" | "draft" | "removed") => () => siteApi.setPhoto(unit, id, state);
  const name = m.web_photo_this();
  return (
    <li className="flex min-w-0 flex-col gap-2 text-sm">
      <img
        src={url}
        alt={caption}
        referrerPolicy="no-referrer"
        className="aspect-4/3 w-full rounded-lg bg-subtle object-cover"
      />
      <div className="flex items-start justify-between gap-3">
        <span className="min-w-0 font-medium">{caption}</span>
        {live ? (
          <Badge tone="success">{m.web_page_live()}</Badge>
        ) : (
          <Badge>{m.web_page_draft()}</Badge>
        )}
      </div>
      <span className="text-muted-foreground">
        {children.length > 0
          ? m.web_photo_on_it({ names: children.map((one) => one.name).join(", ") })
          : m.web_photo_none_on_it()}
      </span>
      {can.publish && (
        <div className="mt-auto flex flex-wrap gap-2">
          <Button
            className="pointer-coarse:min-h-11"
            aria-label={`${live ? m.web_hide() : m.web_show()} ${caption}`}
            onClick={() =>
              live
                ? hide({ done: m.web_hidden({ name: caption }), send: set("draft") })
                : ask({
                    title: m.web_show_ask({ name }),
                    about: m.web_show_about(),
                    action: m.web_show(),
                    done: m.web_shown({ name: caption }),
                    send: set("live"),
                  })
            }
          >
            {live ? m.web_hide() : m.web_show()}
          </Button>
          <Button
            variant="ghost"
            className="pointer-coarse:min-h-11"
            aria-label={`${m.web_remove()} ${caption}`}
            onClick={() =>
              ask({
                title: m.web_remove_ask({ name }),
                about: m.web_photo_remove_about(),
                action: m.web_remove(),
                done: m.web_removed({ name: caption }),
                send: set("removed"),
              })
            }
          >
            {m.web_remove()}
          </Button>
        </div>
      )}
    </li>
  );
}
