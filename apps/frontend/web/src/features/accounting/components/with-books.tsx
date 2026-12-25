import type { BookCalendar, Books } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { NotebookIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { keys } from "../hooks/books-api";
import { useBooks } from "../hooks/use-books";
import { StartSheet } from "./start-sheet";

export type OpenBooks = Books & { calendar: BookCalendar };

type Shared = { title: string; canSetUp: boolean; children: (books: OpenBooks) => ReactNode };

/** Every accounting page needs open books: without them it offers to start, once for all pages. */
export function WithBooks({ unit, ...page }: Shared & { unit: string | null }) {
  if (!unit) return <PickUnit title={page.title} />;
  return <Gate key={unit} unit={unit} {...page} />;
}

function Gate({ unit, title, canSetUp, children }: Shared & { unit: string }) {
  const client = useQueryClient();
  const query = useBooks(unit);
  const [starting, start] = useState(false);
  if (query.data?.calendar) return children({ ...query.data, calendar: query.data.calendar });
  return (
    <Page>
      <PageHeader title={title} />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {() => (
              <EmptyState
                icon={<NotebookIcon aria-hidden />}
                title={m.acc_none()}
                description={canSetUp ? m.acc_none_hint() : m.acc_none_wait()}
                action={
                  canSetUp && (
                    <Button variant="primary" onClick={() => start(true)}>
                      {m.acc_open()}
                    </Button>
                  )
                }
              />
            )}
          </ListState>
        </Card>
      </Block>
      {starting && query.data && (
        <StartSheet
          unit={unit}
          today={query.data.today}
          onOpened={(books) => {
            client.setQueryData(keys.books(unit), books);
            toast.success(m.acc_opened());
          }}
          onClose={() => start(false)}
        />
      )}
    </Page>
  );
}
