import type {
  CourseCertificate,
  CourseLearner,
  CourseProgramme,
} from "@cendekia/api-client/course";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CertificateIcon, PencilSimpleIcon, PrinterIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { Facts } from "~/components/display/fact-list";
import { AskDialog } from "~/components/forms/ask-dialog";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { attendedText, certificateKinds, creditText } from "~/lib/course";
import { shortPlainDay } from "~/lib/day-text";

import { courseApi } from "../hooks/course-api";
import { hasLeft, isReady, learnerStanding } from "../model/standing";
import { CertificateSheet } from "./certificate-sheet";
import { EndLearnerSheet } from "./end-learner-sheet";
import { ScoresSheet } from "./scores-sheet";

export type LearnerAccess = {
  manage: boolean;
  score: boolean;
  certify: boolean;
  withdraw: boolean;
};
type Asked =
  | { step: "scores" | "end" | "certify" }
  | { step: "print" | "withdraw"; certificate: CourseCertificate };
type Props = {
  unit: string;
  learner: CourseLearner;
  programme: CourseProgramme;
  today: string;
  can: LearnerAccess;
  onSaved: (text: string) => void;
  onClose: () => void;
};

/** How far one learner is, and what the caller may do next (0065 FR-010 to FR-013). */
export function LearnerSheet(props: Props) {
  const { learner, programme, today, can, onClose } = props;
  const [asked, ask] = useState<Asked>();
  if (asked && asked.step !== "certify")
    return <Step {...props} asked={asked} back={() => ask(undefined)} />;
  const standing = learnerStanding(learner, programme, today);
  const ends = can.manage && !hasLeft(learner, today);
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{learner.name}</SheetTitle>
          <SheetDescription>{programme.name}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <div className="flex flex-col gap-6">
            <div>
              <Badge tone={standing.tone}>{standing.name()}</Badge>
              <Facts className="mt-3" items={factsOf(learner)} />
            </div>
            <section className="flex flex-col gap-1">
              <h3 className="font-medium">{m.crs_scores()}</h3>
              <Facts items={scoreLines(learner, programme)} />
              {can.score && (
                <Button
                  className="mt-2 self-start pointer-coarse:min-h-11"
                  onClick={() => ask({ step: "scores" })}
                >
                  <PencilSimpleIcon aria-hidden />
                  {m.crs_scores_set()}
                </Button>
              )}
            </section>
            {learner.certificates.length > 0 && (
              <section className="flex flex-col gap-2">
                <h3 className="font-medium">{m.crs_certificates()}</h3>
                {learner.certificates.map((certificate) => (
                  <Certificate
                    key={certificate.id}
                    certificate={certificate}
                    onPrint={() => ask({ step: "print", certificate })}
                    onWithdraw={
                      can.withdraw ? () => ask({ step: "withdraw", certificate }) : undefined
                    }
                  />
                ))}
              </section>
            )}
          </div>
        </SheetBody>
        {(ends || (can.certify && isReady(learner, programme))) && (
          <SheetFooter>
            {ends && (
              <Button
                variant="ghost"
                className="pointer-coarse:min-h-11"
                onClick={() => ask({ step: "end" })}
              >
                {m.crs_learner_end()}
              </Button>
            )}
            {can.certify && isReady(learner, programme) && (
              <Button
                variant="primary"
                className="sm:ml-auto pointer-coarse:min-h-11"
                onClick={() => ask({ step: "certify" })}
              >
                <CertificateIcon aria-hidden />
                {m.crs_certify()}
              </Button>
            )}
          </SheetFooter>
        )}
        {asked?.step === "certify" && (
          <AskDialog
            title={m.crs_certify_ask({ name: learner.name })}
            about={m.crs_certify_about()}
            action={m.crs_certify()}
            send={() => courseApi.certify(props.unit, learner.id)}
            onDone={() => {
              props.onSaved(m.crs_certify_done());
              ask(undefined);
            }}
            onClose={() => ask(undefined)}
          />
        )}
      </SheetContent>
    </Sheet>
  );
}

const factsOf = ({ joined, left, leaveReason, progress }: CourseLearner) => [
  { label: m.crs_joined(), value: shortPlainDay(joined) },
  ...(left ? [{ label: m.crs_left_on(), value: shortPlainDay(left) }] : []),
  ...(leaveReason ? [{ label: m.grd_reason(), value: leaveReason }] : []),
  { label: m.crs_attendance(), value: attendedText(progress) },
  ...(progress.creditTenths === undefined
    ? []
    : [{ label: m.crs_credits(), value: creditText(progress.creditTenths) }]),
];

const scoreLines = ({ scores }: CourseLearner, { materials, pass }: CourseProgramme) =>
  materials.map(({ id, name }) => {
    const score = scores.find(({ materialId }) => materialId === id)?.score;
    if (score === undefined) return { label: name, value: "–" };
    return {
      label: name,
      value: score < pass ? m.crs_score_below({ score: formatNumber(score) }) : formatNumber(score),
    };
  });

function Certificate({
  certificate,
  onPrint,
  onWithdraw,
}: {
  certificate: CourseCertificate;
  onPrint: () => void;
  onWithdraw?: () => void;
}) {
  const { kind, number, issuedOn, cancelReason } = certificate;
  return (
    <article
      aria-label={number}
      className="flex flex-col gap-1 rounded-lg bg-subtle px-4 py-3 text-sm"
    >
      <p className="font-medium">{certificateKinds[kind]()}</p>
      <p className="text-muted-foreground tabular">
        {m.crs_certificate_line({ number, date: shortPlainDay(issuedOn) })}
      </p>
      {cancelReason === undefined ? (
        <div className="mt-1 flex flex-wrap gap-2">
          <Button className="pointer-coarse:min-h-11" onClick={onPrint}>
            <PrinterIcon aria-hidden />
            {m.crs_certificate_open()}
          </Button>
          {onWithdraw && (
            <Button variant="ghost" className="pointer-coarse:min-h-11" onClick={onWithdraw}>
              {m.crs_withdraw()}
            </Button>
          )}
        </div>
      ) : (
        <p>{m.crs_withdrawn_because({ reason: cancelReason })}</p>
      )}
    </article>
  );
}

function Step({
  unit,
  learner,
  programme,
  today,
  asked,
  onSaved,
  back,
}: Props & { asked: Exclude<Asked, { step: "certify" }>; back: () => void }) {
  const settle = (text: string) => {
    onSaved(text);
    back();
  };
  switch (asked.step) {
    case "print":
      return <CertificateSheet certificate={asked.certificate} onClose={back} />;
    case "withdraw":
      return (
        <ReasonDialog
          title={m.crs_withdraw()}
          about={m.crs_withdraw_about({ number: asked.certificate.number })}
          action={m.crs_withdraw()}
          example={m.crs_withdraw_example()}
          send={(reason) => courseApi.cancelCertificate(unit, asked.certificate.id, reason)}
          onDone={() => settle(m.crs_withdrawn())}
          onClose={back}
        />
      );
    case "end":
      return (
        <EndLearnerSheet
          {...{ unit, learner, today }}
          onSaved={() => settle(m.crs_learner_ended({ name: learner.name }))}
          onClose={back}
        />
      );
    default:
      return (
        <ScoresSheet
          {...{ unit, learner, programme }}
          onSaved={() => settle(m.crs_scores_saved())}
          onClose={back}
        />
      );
  }
}
