import { m } from "@cendekia/i18n/messages";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useState } from "react";

import { PageMessage } from "~/components/states/page-message";

import type { Access } from "../model/access";
import { ConsentPanel } from "./consent-panel";
import { NoticePanel } from "./notice-panel";
import { RequestsPanel } from "./requests-panel";

type View = "requests" | "consent" | "notice";

/** The school's duties over personal data: requests with their deadlines, guardians' consent, and the notice. */
export function PrivacyPage({ unit, can }: { unit: string | null; can: Access }) {
  const views = [
    { value: "requests" as const, label: m.privacy_requests(), shown: can.requests },
    { value: "consent" as const, label: m.privacy_consent(), shown: can.consent },
    { value: "notice" as const, label: m.privacy_notice(), shown: can.notice },
  ].filter(({ shown }) => shown);
  const [chosen, setChosen] = useState<View>();
  const view = chosen ?? views[0]?.value;
  return (
    <Page>
      <PageHeader title={m.nav_privacy()} />
      <Block className="grid gap-3">
        {!unit || !view ? (
          <PageMessage>{unit ? m.pupil_denied() : m.pupil_choose()}</PageMessage>
        ) : (
          <>
            {views.length > 1 && (
              <Segmented
                label={m.privacy_view()}
                value={view}
                onChange={setChosen}
                options={views}
                className="sm:justify-self-start"
              />
            )}
            {view === "requests" && <RequestsPanel key={unit} unit={unit} can={can} />}
            {view === "consent" && (
              <ConsentPanel key={unit} unit={unit} canRecord={can.recordConsent} />
            )}
            {view === "notice" && <NoticePanel key={unit} unit={unit} />}
          </>
        )}
      </Block>
    </Page>
  );
}
