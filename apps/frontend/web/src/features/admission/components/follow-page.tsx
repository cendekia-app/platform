import type { OwnApplication } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage, refusalOf } from "~/api/errors";
import { Facts } from "~/components/display/fact-list";
import { AnswerParts } from "~/components/forms/answer-parts";
import { Failure, FormDialog } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { admissionCode, followLink } from "~/lib/admission-paths";
import { ownMoves, standingOf } from "~/lib/admission-standing";
import { InLanguage } from "~/lib/page-language";

import { ownApplicationApi } from "../hooks/own-application-api";
import { ownApplicant } from "../model/applicant-facts";
import { familyFacts } from "../model/family-facts";
import { familyForm } from "../model/form";
import { waveName } from "../model/intake";
import { AskDialog } from "./ask-dialog";
import { FamilyFields } from "./family-fields";
import { OwnReRegistration } from "./own-re-registration";
import { OwnSelection } from "./own-selection";
import { OwnSteps } from "./own-steps";
import { PhotoList } from "./photo-list";
import { PublicFailure, PublicPage } from "./public-page";
import { PrintLetter } from "./result-letter";

const ownKey = ["admission", "own"];

/** A family follows and finishes its application with the code (spec 0039). */
export function FollowPage() {
  const client = useQueryClient();
  const [code, setCode] = useState(() => admissionCode(window.location.hash));
  const own = useQuery({
    // The code never becomes part of a key.
    queryKey: ownKey,
    queryFn: () => ownApplicationApi.read(code ?? ""),
    enabled: !!code,
    gcTime: 0,
  });
  const open = (next: string | undefined) => {
    client.removeQueries({ queryKey: ownKey });
    window.history.replaceState(null, "", next ? followLink(next) : window.location.pathname);
    setCode(next);
  };
  const unknown = own.isError && refusalOf(own.error) === "not-found";
  const read = !unknown && code ? own.data : undefined;
  return (
    <InLanguage language={read?.wave.language}>
      {!code || unknown ? (
        <CodeForm refused={unknown ? errorMessage(own.error) : undefined} onOpen={open} />
      ) : read ? (
        <Followed
          code={code}
          own={read}
          onChanged={(next) => client.setQueryData(ownKey, next)}
          onLeave={() => open(undefined)}
        />
      ) : (
        <Reading error={own.error} retry={() => void own.refetch()} />
      )}
    </InLanguage>
  );
}

const Reading = ({ error, retry }: { error: unknown; retry: () => void }) => (
  <PublicPage title={m.apply_label()}>
    {error ? (
      <PublicFailure text={errorMessage(error)} retry={retry} />
    ) : (
      <Skeleton className="h-96" />
    )}
  </PublicPage>
);

function CodeForm({
  refused,
  onOpen,
}: {
  refused: string | undefined;
  onOpen: (code: string) => void;
}) {
  const [wrong, setWrong] = useState(refused);
  return (
    <PublicPage title={m.apply_follow()} description={m.apply_follow_about()}>
      <form
        noValidate
        autoComplete="off"
        className="grid gap-4 sm:max-w-sm"
        onChange={() => setWrong(undefined)}
        onSubmit={(event) => {
          event.preventDefault();
          const typed = new FormData(event.currentTarget).get("code");
          const code = typeof typed === "string" ? admissionCode(typed) : undefined;
          if (code) onOpen(code);
          else setWrong(m.apply_code_short());
        }}
      >
        <Field label={m.apply_code()} error={wrong}>
          <Input name="code" maxLength={40} autoCapitalize="characters" className="font-mono" />
        </Field>
        <Button type="submit" variant="primary">
          {m.apply_follow_open()}
        </Button>
      </form>
    </PublicPage>
  );
}

type Followable = {
  code: string;
  own: OwnApplication;
  onChanged: (next: OwnApplication) => void;
};

/** What a family reads after sending: the next step, its photos and the details it gave. */
function Sent({ code, own, onChanged, onCorrect }: Followable & { onCorrect: () => void }) {
  const moves = ownMoves(own);
  const { wave } = own;
  return (
    <>
      {own.state === "registered" && own.steps.length > 0 && (
        <OwnSelection code={code} own={own} onChanged={onChanged} />
      )}
      {moves.correct && wave.documents.length > 0 && (
        <PhotoList code={code} own={own} documents={wave.documents} onChanged={onChanged} />
      )}
      {own.later && (
        <OwnReRegistration code={code} own={own} later={own.later} onChanged={onChanged} />
      )}
      <section className="flex min-w-0 flex-col gap-1">
        <div className="flex items-center justify-between gap-4">
          <h2 className="text-md font-semibold">{m.apply_details()}</h2>
          {moves.correct && <Button onClick={() => onCorrect()}>{m.adm_edit()}</Button>}
        </div>
        <Facts items={familyFacts(own)} />
        <AnswerParts
          parts={own.sections}
          writes={() => moves.correct}
          save={({ key }, answers, agreed) =>
            ownApplicationApi.saveAnswers(code, key, { answers, agreed })
          }
          onSaved={onChanged}
          explain={errorMessage}
        />
      </section>
    </>
  );
}

function Followed({ code, own, onChanged, onLeave }: Followable & { onLeave: () => void }) {
  const [asking, ask] = useState<"correct" | "withdraw">();
  const saved = (message: string) => (next: OwnApplication) => {
    ask(undefined);
    toast.success(message);
    onChanged(next);
  };
  const accept = useCommand<void, OwnApplication>({
    send: () => ownApplicationApi.answer(code, "accept"),
    done: saved(m.apply_seat_taken()),
  });
  const standing = standingOf(own);
  const moves = ownMoves(own);
  const { wave } = own;
  const applicant = ownApplicant(own);
  return (
    <PublicPage
      title={own.child.name}
      description={`${own.schoolName}, ${waveName(wave)}. ${m.adm_grade_year({ grade: wave.gradeLevel, year: wave.schoolYear })}`}
    >
      <section className="flex flex-col items-start gap-3 rounded-xl bg-subtle p-4">
        <Badge tone={standing.tone}>{standing.title}</Badge>
        {standing.text && <p className="text-sm wrap-anywhere">{standing.text}</p>}
        <div className="flex flex-wrap gap-2 empty:hidden">
          {moves.accept && (
            <Button variant="primary" loading={accept.busy} onClick={() => accept.run()}>
              {m.apply_take_seat()}
            </Button>
          )}
          {applicant && (
            <PrintLetter
              {...applicant}
              status={own.state}
              decidedOn={own.decidedOn}
              offerUntil={own.offerUntil}
              reservePlace={own.reservePlace}
              papers={wave.laterDocuments}
              ownPapers={wave.ownPapers}
            />
          )}
        </div>
        {own.state === "returned" && (
          <p className="text-sm text-muted-foreground">{m.apply_returned_about()}</p>
        )}
        <Failure text={accept.failure} />
      </section>
      {moves.fill ? (
        <OwnSteps
          code={code}
          own={own}
          onChanged={onChanged}
          onSent={saved(own.state === "returned" ? m.apply_sent_again() : m.apply_sent())}
        />
      ) : (
        <Sent {...{ code, own, onChanged }} onCorrect={() => ask("correct")} />
      )}
      <div className="flex flex-wrap justify-between gap-2 border-t pt-5">
        <Button variant="ghost" onClick={onLeave}>
          {m.apply_other_code()}
        </Button>
        {moves.withdraw && (
          <Button variant="danger" onClick={() => ask("withdraw")}>
            {m.apply_withdraw()}
          </Button>
        )}
      </div>
      {asking === "correct" && (
        <FormDialog
          wide
          title={m.adm_edit()}
          submit={m.adm_save()}
          send={async (_, form) => ownApplicationApi.correct(code, familyForm(form))}
          onSaved={saved(m.adm_saved())}
          onClose={() => ask(undefined)}
        >
          {(errors, changed) => <FamilyFields family={own} errors={errors} changed={changed} />}
        </FormDialog>
      )}
      {asking === "withdraw" && (
        <AskDialog
          danger
          title={m.apply_withdraw_ask({ name: own.child.name })}
          about={m.apply_withdraw_about()}
          submit={m.apply_withdraw()}
          keep={m.apply_keep()}
          send={() => ownApplicationApi.answer(code, "withdraw")}
          onSaved={saved(m.apply_withdrawn())}
          onClose={() => ask(undefined)}
        />
      )}
    </PublicPage>
  );
}
