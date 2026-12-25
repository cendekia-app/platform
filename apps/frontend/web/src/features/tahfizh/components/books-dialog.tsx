import type { ReadingBook } from "@cendekia/api-client/tahfizh";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { ArrowUpIcon, PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";

import { tahfizhApi } from "../hooks/tahfizh-api";

/** The server's own limits. */
const mostBooks = 40;
const mostPages = 700;

type Draft = { key: string; id?: string; name: string; pages: string };
const blank = (): Draft => ({ key: crypto.randomUUID(), name: "", pages: "" });

/** The books pupils learn to read from, in the order they go through them (0061 FR-012). */
export function BooksDialog({
  unit,
  books,
  onSaved,
  onClose,
}: {
  unit: string;
  books: readonly ReadingBook[];
  onSaved: () => void;
  onClose: () => void;
}) {
  const [rows, setRows] = useState<Draft[]>(() =>
    books
      .filter(({ archived }) => !archived)
      .map(({ id, name, pages }) => ({ key: id, id, name, pages: String(pages) })),
  );
  const send = () =>
    tahfizhApi.setBooks(unit, {
      books: rows.map(({ id, name, pages }) => ({ ...(id && { id }), name, pages: Number(pages) })),
    });
  return (
    <FormDialog
      title={m.thf_books()}
      description={m.thf_books_hint()}
      submit={m.thf_books_save()}
      send={send}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => {
        const change = (next: Draft[]) => {
          setRows(next);
          changed();
        };
        const set = (key: string, part: Partial<Draft>) =>
          change(rows.map((row) => (row.key === key ? { ...row, ...part } : row)));
        return (
          <fieldset className="flex min-w-0 flex-col gap-2">
            <legend className="sr-only">{m.thf_books()}</legend>
            {rows.length === 0 ? (
              <p className="text-sm text-muted-foreground">{m.thf_books_none()}</p>
            ) : (
              <div className="flex gap-2 text-xs text-muted-foreground" aria-hidden>
                <span className="min-w-0 flex-1">{m.thf_books_name()}</span>
                <span className="w-20">{m.thf_books_pages()}</span>
                <span className="w-20 pointer-coarse:w-24" />
              </div>
            )}
            {rows.map(({ key, name, pages }, index) => {
              const number = String(index + 1);
              return (
                <div key={key} className="flex items-center gap-2">
                  <Input
                    aria-label={m.thf_book_name_number({ number })}
                    required
                    maxLength={60}
                    pattern=".*\S.*"
                    title={m.form_required()}
                    placeholder={m.thf_books_name_example()}
                    className="min-w-0 flex-1"
                    value={name}
                    onChange={({ target }) => set(key, { name: target.value })}
                  />
                  <Input
                    aria-label={m.thf_book_pages_number({ number })}
                    type="number"
                    inputMode="numeric"
                    required
                    min={1}
                    max={mostPages}
                    className="w-20"
                    value={pages}
                    onChange={({ target }) => set(key, { pages: target.value })}
                  />
                  <div className="flex shrink-0">
                    <Button
                      variant="ghost"
                      size="icon"
                      className="pointer-coarse:size-11"
                      aria-label={m.thf_book_up({ number })}
                      disabled={index === 0}
                      onClick={() => {
                        const [moved] = rows.slice(index, index + 1);
                        if (moved)
                          change(
                            rows.filter((row) => row !== moved).toSpliced(index - 1, 0, moved),
                          );
                      }}
                    >
                      <ArrowUpIcon aria-hidden />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="pointer-coarse:size-11"
                      aria-label={m.thf_book_remove({ number })}
                      onClick={() => change(rows.filter((row) => row.key !== key))}
                    >
                      <TrashIcon aria-hidden />
                    </Button>
                  </div>
                </div>
              );
            })}
            {rows.length < mostBooks && (
              <Button
                className="self-start pointer-coarse:min-h-11"
                onClick={() => change([...rows, blank()])}
              >
                <PlusIcon aria-hidden />
                {m.thf_book_add()}
              </Button>
            )}
          </fieldset>
        );
      }}
    </FormDialog>
  );
}
