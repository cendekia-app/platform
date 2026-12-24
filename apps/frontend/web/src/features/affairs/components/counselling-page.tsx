import { ApiError } from "@cendekia/api-client";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ChatsCircleIcon, LockIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { affairsApi, keys } from "../hooks/affairs-api";
import { guidanceFields } from "../model/counselling";
import { FilePage } from "./file-page";
import { NoteSheet } from "./note-sheet";

type Props = { unit: string | null; canWrite: boolean };

/**
 * Counselling notes (spec 0042 FR-011 to FR-014). `catatan` names a note and never the pupil, because an address is
 * logged. Nothing here is exported or kept in memory after the screen closes.
 */
export function CounsellingPage({ unit, canWrite }: Props) {
  const [note, open] = useQueryState("catatan", parseAsString.withOptions({ history: "push" }));
  if (!unit) return <PickUnit title={m.aff_bk()} />;
  if (note)
    return <FilePage key={note} {...{ unit, canWrite, note }} onBack={() => void open(null)} />;
  return <Counselled key={unit} {...{ unit, canWrite }} onOpen={(id) => void open(id)} />;
}

const isClosed = (error: unknown) =>
  error instanceof ApiError && error.type?.endsWith("/problems/affairs-counsellors-only");

function Counselled({
  unit,
  canWrite,
  onOpen,
}: {
  unit: string;
  canWrite: boolean;
  onOpen: (note: string) => void;
}) {
  const [writing, write] = useState(false);
  const query = useQuery({
    queryKey: keys.counselled(unit),
    queryFn: () => affairsApi.counselled(unit),
    gcTime: 0,
  });
  if (isClosed(query.error))
    return (
      <Page>
        <PageHeader title={m.aff_bk()} />
        <Block>
          <Card>
            <EmptyState
              icon={<LockIcon />}
              title={m.aff_bk_closed()}
              description={m.aff_bk_closed_hint()}
            />
          </Card>
        </Block>
      </Page>
    );
  const empty = query.data?.length === 0;
  const add = canWrite && query.data && (
    <Button variant="primary" onClick={() => write(true)}>
      <PlusIcon aria-hidden />
      {m.aff_bk_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.aff_bk()} meta={[m.aff_bk_only()]} actions={!empty && add} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<ChatsCircleIcon />}
                  title={m.aff_bk_empty()}
                  description={m.aff_bk_empty_hint()}
                  action={add}
                />
              ) : undefined
            }
          >
            {(items) => (
              <DataList
                columns={[
                  { label: m.aff_pupil(), main: true },
                  { label: m.aff_class(), width: "w-20" },
                  { label: m.aff_bk_field(), width: "w-24", hide: "@xl" },
                  { label: m.aff_bk_last(), width: "w-36", strong: true },
                  { label: m.aff_bk_follow_on(), width: "w-40", hide: "@2xl" },
                  { label: m.aff_bk_notes(), width: "w-20", align: "right", hide: "@xl" },
                ]}
                rows={items.map(
                  ({ noteId, pupil, className, field, heldOn, followUpOn, notes }) => ({
                    key: noteId,
                    onClick: () => onOpen(noteId),
                    cells: [
                      pupil.name || m.aff_gone(),
                      className || m.aff_no_class(),
                      guidanceFields[field](),
                      formatDate(new Date(heldOn)),
                      followUpOn ? formatDate(new Date(followUpOn)) : "–",
                      formatNumber(notes),
                    ],
                  }),
                )}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {writing && (
        <NoteSheet
          unit={unit}
          onSaved={({ notes: [first] }) => {
            toast.success(m.aff_bk_saved());
            if (first) onOpen(first.id);
          }}
          onClose={() => write(false)}
        />
      )}
    </Page>
  );
}
