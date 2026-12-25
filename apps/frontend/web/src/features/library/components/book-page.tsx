import type { LibraryBook, LibraryCopy } from "@cendekia/api-client/library";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { BookOpenTextIcon, PencilSimpleIcon, PlusIcon, PrinterIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";

import { keys, libraryApi } from "../hooks/library-api";
import { BookSheet } from "./book-sheet";
import { CopiesFields, copiesIn } from "./copies-fields";
import { CopiesList } from "./copies-list";
import { CopySheet } from "./copy-sheet";
import { LabelsPrint } from "./labels-print";

type Props = { unit: string; onBack: () => void };

/** One title with its copies. */
export function BookPage({ id, ...props }: Props & { id: string }) {
  const { unit, onBack } = props;
  const query = useQuery({
    queryKey: keys.book(unit, id),
    queryFn: () => libraryApi.book(unit, id),
  });
  if (query.data)
    return <Opened book={query.data} {...props} onReload={() => void query.refetch()} />;
  return <LoadingPage query={query} title={m.lib_book()} back={m.lib_back()} onBack={onBack} />;
}

type Asking = "edit" | "copies" | "print" | { copy: LibraryCopy };
const bookIcon = <BookOpenTextIcon />;

function Opened({
  book,
  unit,
  onBack,
  onReload,
}: Props & { book: LibraryBook; onReload: () => void }) {
  const client = useQueryClient();
  const [asking, ask] = useState<Asking>();
  const [chosen, choose] = useState<Set<string>>(() => new Set());
  const saved = (message: () => string) => (next: LibraryBook) => {
    client.setQueryData(keys.book(unit, book.id), next);
    void client.invalidateQueries({ queryKey: keys.books(unit) });
    ask(undefined);
    toast.success(message());
  };
  // A refused change may mean that somebody else changed the title.
  const close = () => {
    ask(undefined);
    onReload();
  };
  const { canEdit, copies } = book;
  // Labels of the chosen copies, or of every copy in use.
  const labels = copies.filter(({ id, state }) =>
    chosen.size ? chosen.has(id) : state === "available",
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.lib_back()} onBack={onBack}>
            {book.title}
          </BackTitle>
        }
        actions={
          canEdit && (
            <>
              {labels.length > 0 && (
                <Button onClick={() => ask("print")}>
                  <PrinterIcon aria-hidden />
                  {m.lib_labels({ count: formatNumber(labels.length) })}
                </Button>
              )}
              <Button onClick={() => ask("edit")}>
                <PencilSimpleIcon aria-hidden />
                {m.tt_edit()}
              </Button>
              <Button variant="primary" onClick={() => ask("copies")}>
                <PlusIcon aria-hidden />
                {m.lib_copies_add()}
              </Button>
            </>
          )
        }
      />
      <Block className="grid items-start gap-3 lg:grid-cols-[2fr_1fr]">
        <Card className="order-last lg:order-first">
          <CopiesList
            {...{ copies, chosen }}
            onChoose={canEdit ? choose : undefined}
            onOpen={canEdit ? (copy) => ask({ copy }) : undefined}
          />
        </Card>
        <AboutBook book={book} />
      </Block>
      {asking === "edit" && (
        <BookSheet unit={unit} one={book} onSaved={saved(m.lib_book_saved)} onClose={close} />
      )}
      {asking === "copies" && (
        <FormDialog
          title={m.lib_copies_add()}
          submit={m.lib_add()}
          send={(_, form) => libraryApi.addCopies(unit, book, copiesIn(form))}
          onSaved={saved(m.lib_copies_added)}
          onClose={close}
        >
          {(errors, changed) => <CopiesFields {...{ errors, changed }} />}
        </FormDialog>
      )}
      {asking === "print" && (
        <LabelsPrint
          {...{ unit, copies: labels, callNumber: book.callNumber }}
          onDone={() => ask(undefined)}
        />
      )}
      {typeof asking === "object" && (
        <CopySheet
          {...{ unit, copy: asking.copy }}
          onSaved={saved(m.lib_copy_saved)}
          onClose={close}
        />
      )}
    </Page>
  );
}

function AboutBook({ book }: { book: LibraryBook }) {
  return (
    <Card>
      <CardHeader icon={bookIcon} title={m.lib_about_book()} />
      <CardBody>
        <Facts
          items={[
            { label: m.lib_authors(), value: book.authors || "–" },
            { label: m.lib_publisher(), value: book.publisher || "–" },
            { label: m.lib_year(), value: book.year ?? "–" },
            { label: m.lib_isbn(), value: book.isbn || "–" },
            { label: m.lib_call_number(), value: book.callNumber || "–" },
            { label: m.lib_subject(), value: book.subject || "–" },
            {
              label: m.lib_use(),
              value: book.lendable ? m.lib_use_lend() : m.lib_read_only(),
            },
          ]}
        />
      </CardBody>
    </Card>
  );
}
