import { m } from "@cendekia/i18n/messages";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useQueryState } from "nuqs";
import type { ReactNode } from "react";

import { PageMessage } from "~/components/states/page-message";

type View = { value: string; label: string; shown: boolean; panel: (unit: string) => ReactNode };

/** A fee page: its title, the views this person may open, and the one in view. */
export function FeePage({
  title,
  unit,
  views,
}: {
  title: string;
  unit: string | null;
  views: View[];
}) {
  const [chosen, setChosen] = useQueryState("tab");
  const open = views.filter(({ shown }) => shown);
  const view = open.find(({ value }) => value === chosen) ?? open[0];
  return (
    <Page>
      <PageHeader title={title} />
      <Block className="grid gap-3">
        {!unit || !view ? (
          <PageMessage>{unit ? m.fee_denied() : m.fee_choose()}</PageMessage>
        ) : (
          <>
            {open.length > 1 && (
              <Segmented
                label={m.fee_view()}
                value={view.value}
                onChange={(to) => void setChosen(to)}
                options={open}
                className="sm:justify-self-start"
              />
            )}
            <div key={unit + view.value} className="contents">
              {view.panel(unit)}
            </div>
          </>
        )}
      </Block>
    </Page>
  );
}
