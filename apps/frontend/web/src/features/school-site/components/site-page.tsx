import type { SchoolSite, SiteSettings } from "@cendekia/api-client/communication";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { GlobeIcon } from "@phosphor-icons/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { AskDialog } from "~/components/forms/ask-dialog";
import { PickUnit } from "~/components/states/pick-unit";

import { siteApi, siteKey } from "../hooks/site-api";
import { AddressDialog } from "./address-dialog";
import { NewsTab } from "./news-tab";
import { PagesTab } from "./pages-tab";
import { PhotosTab } from "./photos-tab";

/** The office writes; only the principal shows something to visitors (0072 BR-001). */
export type SiteAccess = { write: boolean; publish: boolean };

/** One step that is asked about first, because everybody can see its result. */
type Question = {
  title: string;
  about: string;
  action: string;
  done: string;
  send: () => Promise<unknown>;
};

/** What every tab gets. */
export type TabProps = {
  unit: string;
  site: SchoolSite;
  can: SiteAccess;
  ask: (question: Question) => void;
  /** Takes something down without asking: it can be shown again at once. */
  hide: (job: Pick<Question, "done" | "send">) => void;
  onSaved: (text: string) => void;
};

/** What the school shows on the web (spec 0072). */
export function SitePage({ unit, can }: { unit: string | null; can: SiteAccess }) {
  return unit ? (
    <Site key={unit} unit={unit} can={can} />
  ) : (
    <PickUnit title={m.nav_school_website()} />
  );
}

type Tab = "pages" | "news" | "photos";

function Site({ unit, can }: { unit: string; can: SiteAccess }) {
  const client = useQueryClient();
  const query = useQuery({ queryKey: siteKey(unit), queryFn: () => siteApi.read(unit) });
  const [tab, show] = useState<Tab>("pages");
  const [asked, ask] = useState<Question>();
  const [addressing, address] = useState(false);
  const site = query.data;
  const settings = site?.settings;
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: siteKey(unit) });
    toast.success(text);
    ask(undefined);
    address(false);
  };
  const hide = useMutation({
    mutationFn: ({ send }: Pick<Question, "done" | "send">) => send(),
    onSuccess: (_, { done }) => settle(done),
  });
  const shared = site && { unit, site, can, ask, hide: hide.mutate, onSaved: settle };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_school_website()}
        actions={
          can.publish &&
          settings && (
            <GateButton
              open={settings.open}
              onClick={() =>
                ask(gate(unit, settings.open, site.pages.filter((p) => p.live).length))
              }
            />
          )
        }
      >
        {settings && (
          <Segmented
            label={m.nav_school_website()}
            value={tab}
            onChange={show}
            options={[
              { value: "pages", label: m.web_tab_pages() },
              { value: "news", label: m.web_tab_news() },
              { value: "photos", label: m.web_tab_photos() },
            ]}
          />
        )}
      </PageHeader>
      {shared && settings ? (
        <Block className="grid items-start gap-3 @4xl:grid-cols-12">
          <div className="min-w-0 @4xl:col-span-8">
            {tab === "pages" && <PagesTab {...shared} />}
            {tab === "news" && <NewsTab {...shared} />}
            {tab === "photos" && <PhotosTab {...shared} />}
          </div>
          <Settings
            settings={settings}
            onChange={can.write ? () => address(true) : undefined}
            className="@4xl:col-span-4"
          />
        </Block>
      ) : (
        <Block>
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => (
                <EmptyState
                  icon={<GlobeIcon />}
                  title={m.web_none()}
                  description={m.web_none_hint()}
                  action={
                    can.write && (
                      <Button variant="primary" onClick={() => address(true)}>
                        {m.web_make()}
                      </Button>
                    )
                  }
                />
              )}
            </ListState>
          </Card>
        </Block>
      )}
      {addressing && (
        <AddressDialog
          unit={unit}
          settings={settings}
          onSaved={() => settle(m.web_saved())}
          onClose={() => address(false)}
        />
      )}
      {asked && (
        <AskDialog
          title={asked.title}
          about={asked.about}
          action={asked.action}
          send={asked.send}
          onDone={() => settle(asked.done)}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}

const GateButton = ({ open, onClick }: { open: boolean; onClick: () => void }) => (
  <Button
    variant={open ? "secondary" : "primary"}
    className="pointer-coarse:min-h-11"
    onClick={onClick}
  >
    {open ? m.web_close_do() : m.web_open_do()}
  </Button>
);

/** Opens the whole site, or closes it. */
const gate = (unit: string, open: boolean, count: number): Question =>
  open
    ? {
        title: m.web_close_ask(),
        about: m.web_close_about(),
        action: m.web_close_do(),
        done: m.web_closed_done(),
        send: () => siteApi.open(unit, false),
      }
    : {
        title: m.web_open_ask(),
        about: m.web_open_about({ count }),
        action: m.web_open_do(),
        done: m.web_opened(),
        send: () => siteApi.open(unit, true),
      };

const Settings = ({
  settings: { address, tagline, open },
  onChange,
  className,
}: {
  settings: SiteSettings;
  onChange?: () => void;
  className: string;
}) => (
  <Card className={className}>
    <CardHeader
      icon={<GlobeIcon />}
      title={m.web_settings()}
      actions={
        onChange && (
          <Button className="pointer-coarse:min-h-11" onClick={onChange}>
            {m.web_change()}
          </Button>
        )
      }
    />
    <CardBody>
      <Facts
        items={[
          { label: m.web_state(), value: open ? m.web_open() : m.web_closed() },
          { label: m.web_address(), value: address },
          { label: m.web_tagline(), value: tagline || m.web_tagline_none() },
        ]}
      />
    </CardBody>
  </Card>
);
