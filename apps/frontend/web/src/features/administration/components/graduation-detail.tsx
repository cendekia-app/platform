import type { Graduate, Graduation } from "@cendekia/api-client/administration";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useState } from "react";
import { toast } from "sonner";

import { SaveBar } from "~/components/forms/save-bar";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";

import { keys, officeApi } from "../hooks/office-api";
import { useGraduateDrafts } from "../hooks/use-graduate-drafts";
import type { GraduationAccess } from "../model/access";
import { DiplomasCard } from "./diplomas-card";
import { DocumentsCard } from "./documents-card";
import { GraduationActions } from "./graduation-actions";
import { GraduationDialogs, type GraduationStep } from "./graduation-dialogs";
import { MarksCard } from "./marks-card";
import { PupilDataSheet } from "./pupil-data-sheet";
import { StateBadge } from "./state-badge";

type Props = {
  unit: string;
  can: GraduationAccess;
  onDirty: (dirty: boolean) => void;
  onBack: () => void;
};

/** One graduation from its first mark to its last diploma number. */
export function GraduationDetail({ id, ...props }: Props & { id: string }) {
  const { unit, onBack } = props;
  const query = useQuery({
    queryKey: keys.graduation(unit, id),
    queryFn: () => officeApi.graduation(unit, id),
    gcTime: 0,
    // Typed marks belong to what is on the screen; a save tells when somebody else changed it.
    refetchOnWindowFocus: false,
  });
  if (query.data) return <Opened g={query.data} {...props} onReload={() => void query.refetch()} />;
  return (
    <LoadingPage
      query={query}
      title={m.nav_graduation()}
      back={m.ofc_graduations_back()}
      onBack={onBack}
    />
  );
}

type View = "marks" | "diplomas" | "documents";

function Opened({
  g,
  unit,
  can,
  onDirty,
  onBack,
  onReload,
}: Props & { g: Graduation; onReload: () => void }) {
  const client = useQueryClient();
  const [step, ask] = useState<GraduationStep>();
  const [view, show] = useState<View>("marks");
  const [completing, complete] = useState<Graduate>();
  const [numbering, setNumbering] = useState(false);
  const issued = g.state === "issued";
  const editable = g.state === "draft" && can.write;
  const done = (message: string, next: Graduation) => {
    client.setQueryData(keys.graduation(unit, g.id), next);
    void client.invalidateQueries({ queryKey: keys.graduations(unit) });
    void client.invalidateQueries({ queryKey: keys.waiting(unit) });
    ask(undefined);
    toast.success(message);
  };
  const entry = useGraduateDrafts(unit, g, (next) => done(m.ofc_marks_saved(), next), onReload);
  const { work } = entry;
  const dirty = work.changes > 0;
  const tell = useEffectEvent(onDirty);
  useEffect(() => tell(dirty), [dirty]);
  // While something is typed, saving it is the one next step.
  const idle = !dirty && !numbering;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.ofc_graduations_back()} onBack={onBack}>
            {m.ofc_graduation_of({ year: g.schoolYear })}
          </BackTitle>
        }
        meta={[
          <StateBadge key="state" state={g.state} />,
          m.ofc_decided_chip({ date: formatDate(g.decidedOn) }),
        ]}
        actions={idle && <GraduationActions {...{ g, can }} onAsk={ask} />}
      />
      {g.reason && <Notice tone="warning" title={m.ofc_returned_why({ reason: g.reason })} />}
      {idle && <Views {...{ issued, view, show }} />}
      <Block className="flex flex-1 flex-col gap-3">
        {view === "documents" ? (
          <DocumentsCard g={g} />
        ) : view === "diplomas" && issued ? (
          <DiplomasCard
            {...{ unit, g, onReload }}
            onDirty={(next) => {
              setNumbering(next);
              onDirty(next);
            }}
            canWrite={can.write}
            onSaved={(next) => done(m.ofc_diplomas_saved(), next)}
          />
        ) : (
          <MarksCard
            {...{ g, entry, editable }}
            onComplete={editable && can.record ? complete : undefined}
          />
        )}
        {(dirty || work.failure) && <SaveBar work={work} action={m.ofc_save()} />}
      </Block>
      {completing && (
        <PupilDataSheet
          unit={unit}
          one={completing}
          onSaved={() => {
            complete(undefined);
            toast.success(m.pupil_saved());
            onReload();
          }}
          onClose={() => complete(undefined)}
        />
      )}
      {step && (
        <GraduationDialogs
          {...{ unit, g, step }}
          onBring={(next) => {
            entry.bring(next);
            show("marks");
            ask(undefined);
          }}
          onDone={(message, next) => {
            done(message, next);
            // A new state opens on what it is for: the documents once issued, else the marks.
            if (next.state !== g.state) show(next.state === "issued" ? "documents" : "marks");
          }}
          onClose={() => {
            ask(undefined);
            // A refused step may mean that somebody else changed it.
            onReload();
          }}
        />
      )}
    </Page>
  );
}

function Views({
  issued,
  view,
  show,
}: {
  issued: boolean;
  view: View;
  show: (view: View) => void;
}) {
  return (
    <Segmented<View>
      className="self-start"
      label={m.nav_graduation()}
      value={view}
      onChange={show}
      options={[
        { value: "marks", label: m.ofc_view_marks() },
        ...(issued ? [{ value: "diplomas" as const, label: m.ofc_view_diplomas() }] : []),
        { value: "documents", label: m.ofc_view_documents() },
      ]}
    />
  );
}
