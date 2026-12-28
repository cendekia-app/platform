import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import type { UseQueryResult } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { BackTitle } from "~/components/page/back-title";

/** A record that is still loading or was refused, with the way back to its list. */
export function LoadingPage({
  query,
  title,
  back,
  onBack,
}: {
  query: UseQueryResult;
  title: string;
  back: string;
  onBack: () => void;
}) {
  return (
    <Page>
      <PageHeader
        title={
          <BackTitle back={back} onBack={onBack}>
            {title}
          </BackTitle>
        }
      />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {() => null}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}
