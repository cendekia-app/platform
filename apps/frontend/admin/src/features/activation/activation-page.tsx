import { listActivationRecords } from "@cendekia/api-client/billing";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

import { consoleError, ok, readOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { usePages } from "~/lib/use-pages";

import { ActivationForm } from "./components/activation-form";
import { ActivationHistory } from "./components/activation-history";
import type { Activation } from "./model/evidence";

/** Signed go-live records: the proof that a school's data was complete before it went to work in Cendekia. */
export function ActivationPage() {
  const [adding, setAdding] = useState(false);
  const [correction, setCorrection] = useState<Activation>();
  const { nameOf } = useDirectory();
  const pages = usePages<Activation>(["activation-records"], (cursor) =>
    ok(listActivationRecords({ limit: 10, cursor }, readOptions)),
  );
  return (
    <Page>
      <PageHeader
        title={m.activation_title()}
        actions={
          <Button variant="primary" disabled={!!pages.error} onClick={() => setAdding(true)}>
            <PlusIcon aria-hidden />
            {m.activation_new()}
          </Button>
        }
      />
      <Block>
        <Card>
          <CardHeader title={m.activation_history()} />
          {pages.error ? (
            <ListError message={consoleError(pages.error)} onRetry={pages.retry} />
          ) : pages.loading ? (
            <ListLoading columns={2} />
          ) : pages.items.length ? (
            <ActivationHistory
              history={{ page: pages }}
              nameOf={nameOf}
              onCorrect={setCorrection}
            />
          ) : (
            <EmptyState
              title={m.activation_empty()}
              description={m.console_activation_none_next()}
            />
          )}
          {pages.more && !pages.error && (
            <CardFooter className="justify-center">
              <Button loading={pages.loadingMore} onClick={pages.more}>
                {m.activation_more()}
              </Button>
            </CardFooter>
          )}
        </Card>
      </Block>
      {adding && <ActivationForm onClose={() => setAdding(false)} />}
      {correction && (
        <ActivationForm correction={correction} onClose={() => setCorrection(undefined)} />
      )}
    </Page>
  );
}
