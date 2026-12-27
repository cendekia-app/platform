import type { CounsellingFile, CounsellingNote } from "@cendekia/api-client/affairs";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Tag } from "@cendekia/ui/components/tag";
import { PencilSimpleIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { isClientError } from "~/api/errors";
import { Told } from "~/components/display/told";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";

import { affairsApi, keys } from "../hooks/affairs-api";
import { guidanceFields } from "../model/counselling";
import { NoteSheet } from "./note-sheet";

type Props = { unit: string; note: string; canWrite: boolean; onBack: () => void };

/** The notes about one pupil, newest meeting first. */
export function FilePage(props: Props) {
  const { unit, note, onBack } = props;
  const query = useQuery({
    queryKey: keys.file(unit, note),
    queryFn: () => affairsApi.file(unit, note),
    gcTime: 0,
  });
  // A refused read ends the view: whoever stops being a counsellor must not keep reading what is still on the screen.
  if (query.data && !isClientError(query.error))
    return <OpenFile {...props} file={query.data} onChanged={() => void query.refetch()} />;
  return <LoadingPage query={query} title={m.aff_bk()} back={m.aff_bk_back()} onBack={onBack} />;
}

const dayOf = (day: string) => formatDate(new Date(day));

function OpenFile({
  unit,
  file: { pupil, className, notes },
  canWrite,
  onChanged,
  onBack,
}: Props & { file: CounsellingFile; onChanged: () => void }) {
  const [writing, write] = useState<"new" | CounsellingNote>();
  const close = () => {
    onChanged();
    write(undefined);
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.aff_bk_back()} onBack={onBack}>
            {pupil.name || m.aff_gone()}
          </BackTitle>
        }
        meta={[className || m.aff_no_class(), m.aff_bk_only()]}
        actions={
          canWrite && (
            <Button variant="primary" onClick={() => write("new")}>
              <PlusIcon aria-hidden />
              {m.aff_bk_add()}
            </Button>
          )
        }
      />
      <Block className="flex max-w-3xl flex-col gap-3">
        {notes.map((note) => (
          <Card key={note.id}>
            <CardHeader
              icon={false}
              title={dayOf(note.heldOn)}
              actions={
                canWrite &&
                note.mine && (
                  <Button
                    size="icon"
                    variant="ghost"
                    aria-label={m.aff_bk_change({ day: dayOf(note.heldOn) })}
                    onClick={() => write(note)}
                  >
                    <PencilSimpleIcon aria-hidden />
                  </Button>
                )
              }
            />
            <CardBody className="flex flex-col gap-3 text-sm">
              <div className="flex flex-wrap gap-1.5">
                <Tag>{guidanceFields[note.field]()}</Tag>
                <Tag>{note.counsellorName ?? m.tch_gone()}</Tag>
                {note.followUpOn && (
                  <Tag>{m.aff_bk_follow_day({ day: dayOf(note.followUpOn) })}</Tag>
                )}
              </div>
              <dl className="flex flex-col gap-3">
                <Told name={m.aff_bk_note()} text={note.note} />
                {note.followUp && <Told name={m.aff_bk_follow()} text={note.followUp} />}
              </dl>
            </CardBody>
          </Card>
        ))}
      </Block>
      {writing && (
        <NoteSheet
          unit={unit}
          studentId={pupil.id}
          note={writing === "new" ? undefined : writing}
          onSaved={() => {
            close();
            toast.success(m.aff_bk_saved());
          }}
          onClose={close}
        />
      )}
    </Page>
  );
}
