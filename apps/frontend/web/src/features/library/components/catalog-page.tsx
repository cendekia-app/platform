import type { LibraryBookPage, LibraryBookSummary } from "@cendekia/api-client/library";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ArrowUpTrayIcon } from "@heroicons/react/20/solid";
import { PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { allPages } from "~/api/all-pages";
import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { DirectoryCard } from "~/components/directory/directory-card";
import { usePrivateList } from "~/components/directory/use-private-list";
import { PickUnit } from "~/components/states/pick-unit";

import { keys, libraryApi } from "../hooks/library-api";
import { bookTable, shelfText } from "../model/book";
import { BookPage } from "./book-page";
import { BookSheet } from "./book-sheet";
import { ImportBooks } from "./import-books";

/** The titles of the school library (spec 0044). `buku` is the title that is open. */
export function CatalogPage({ unit }: { unit: string | null }) {
  if (!unit) return <PickUnit title={m.nav_catalogue()} />;
  return <Catalog key={unit} unit={unit} />;
}

function Catalog({ unit }: { unit: string }) {
  const client = useQueryClient();
  const [id, open] = useQueryState("buku", parseAsString.withOptions({ history: "push" }));
  const list = usePrivateList();
  const [asking, ask] = useState<"add" | "import">();
  const query = useQuery({
    queryKey: [...keys.books(unit), list.token],
    queryFn: () => libraryApi.books(unit, list.term, list.cursor),
    enabled: !id,
  });
  if (id) return <BookPage key={id} {...{ unit, id }} onBack={() => void open(null)} />;
  const refresh = () => void client.invalidateQueries({ queryKey: keys.books(unit) });
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_catalogue()}
        actions={<Actions {...{ unit, query: query.data, term: list.term }} onAsk={ask} />}
      />
      <Block>
        <DirectoryCard<LibraryBookSummary>
          list={list}
          query={query}
          explain={errorMessage}
          placeholder={m.lib_books_search()}
          empty={
            list.term
              ? { title: m.lib_no_match() }
              : { title: m.lib_books_empty(), description: m.lib_books_empty_hint() }
          }
        >
          {(items) => <Books items={items} onOpen={(book) => void open(book)} />}
        </DirectoryCard>
      </Block>
      {asking === "add" && (
        <BookSheet
          unit={unit}
          onSaved={(book) => {
            refresh();
            toast.success(m.lib_book_added());
            void open(book.id);
          }}
          onClose={() => ask(undefined)}
        />
      )}
      {asking === "import" && (
        <ImportBooks unit={unit} onChanged={refresh} onClose={() => ask(undefined)} />
      )}
    </Page>
  );
}

function Actions({
  unit,
  query,
  term,
  onAsk,
}: {
  unit: string;
  query: LibraryBookPage | undefined;
  term: string;
  onAsk: (what: "add" | "import") => void;
}) {
  if (!query) return null;
  return (
    <>
      {query.items.length > 0 && (
        <ExportMenu
          subject={m.lib_books_subject()}
          table={async () =>
            bookTable(await allPages((next) => libraryApi.books(unit, term, next)))
          }
        />
      )}
      {query.canEdit && (
        <>
          <Button onClick={() => onAsk("import")}>
            <ArrowUpTrayIcon aria-hidden />
            {m.lib_import()}
          </Button>
          <Button variant="primary" onClick={() => onAsk("add")}>
            <PlusIcon aria-hidden />
            {m.lib_book_add()}
          </Button>
        </>
      )}
    </>
  );
}

function Books({
  items,
  onOpen,
}: {
  items: readonly LibraryBookSummary[];
  onOpen: (id: string) => void;
}) {
  return (
    <DataList
      columns={[
        { label: m.lib_title(), main: true },
        { label: m.lib_call_number(), width: "w-36", hide: "@xl" },
        { label: m.lib_subject(), width: "w-44", hide: "@3xl" },
        { label: m.lib_shelf(), width: "w-28", strong: true },
      ]}
      rows={items.map((one) => ({
        key: one.id,
        onClick: () => onOpen(one.id),
        cells: [
          <span key="title" className="flex min-w-0 flex-col">
            <span className="line-clamp-2">{one.title}</span>
            <span className="line-clamp-1 font-normal text-muted-foreground">{one.authors}</span>
          </span>,
          one.callNumber || "–",
          one.subject || "–",
          one.lendable ? shelfText(one) : m.lib_read_only(),
        ],
      }))}
    />
  );
}
