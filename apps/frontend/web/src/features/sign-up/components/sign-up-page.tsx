import type { PublishedPlan, Signup } from "@cendekia/api-client/billing";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { ListError } from "@cendekia/ui/components/list-state";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useEffect, useState } from "react";

import { errorMessage, refusalOf } from "~/api/errors";

import { signUpApi } from "../hooks/sign-up-api";
import { type Draft, draftOf, forgetDraft, keepDraft, readDraft } from "../model/draft";
import { EstimateStep } from "./estimate-step";
import { RequestForm } from "./request-form";
import { RequestStatus } from "./request-status";
import { SignUpFrame } from "./sign-up-frame";

type Entry = {
  /** The way in; present while nobody is signed in. */
  signIn?: ReactNode;
  exit?: ReactNode;
};
const mineKey = ["sign-up", "mine"];

/** A school sees what Cendekia costs, asks to join and follows its request, all at one address (spec 0052). */
export function SignUpPage({ signIn, exit }: Entry) {
  const plans = useQuery({
    queryKey: ["sign-up", "plans"],
    queryFn: signUpApi.plans,
    retry: false,
  });
  const mine = useQuery({
    queryKey: mineKey,
    queryFn: signUpApi.mine,
    enabled: !signIn,
    retry: false,
  });
  const closed = refusalOf(plans.error) === "not-found" || plans.data?.items.length === 0;
  const failed = mine.error ?? (closed ? null : plans.error);
  const way = signIn ? (
    <Button asChild variant="ghost">
      <a href="/sign-in">{m.entry_signin()}</a>
    </Button>
  ) : (
    exit
  );
  if (failed)
    return (
      <SignUpFrame title={m.signup_title()} aside={way}>
        <Card>
          <ListError
            message={errorMessage(failed)}
            onRetry={() => void Promise.all([plans.refetch(), mine.refetch()])}
          />
        </Card>
      </SignUpFrame>
    );
  if (plans.isPending || (!signIn && mine.isPending))
    return (
      <SignUpFrame aside={way}>
        <Skeleton className="h-96 rounded-xl" />
      </SignUpFrame>
    );
  return (
    <Journey
      key={mine.data?.id}
      plans={closed ? [] : (plans.data?.items ?? [])}
      request={mine.data ?? undefined}
      signIn={signIn}
      way={way}
    />
  );
}

type Stage = "estimate" | "form" | "status";
const started = "form";
const stageLeft = () => (window.location.hash === `#${started}` ? "form" : "estimate");

function Journey({
  plans,
  request,
  signIn,
  way,
}: {
  plans: PublishedPlan[];
  request: Signup | undefined;
  signIn: ReactNode;
  way: ReactNode;
}) {
  const client = useQueryClient();
  const shown = request && request.state !== "cancelled" ? request : undefined;
  const [draft, setDraft] = useState<Draft>(() =>
    shown?.state === "submitted" ? draftOf(shown) : readDraft(),
  );
  // Signing in reloads the page; the "#form" it left behind brings the person back to where they were.
  const [stage, setStage] = useState<Stage>(() => (shown ? "status" : stageLeft()));
  const go = (next: Stage) => {
    window.history.replaceState(
      null,
      "",
      next === "form" ? `#${started}` : window.location.pathname,
    );
    setStage(next);
    window.scrollTo({ top: 0 });
  };
  useEffect(() => {
    if (shown?.state !== "submitted") keepDraft(draft);
  }, [draft, shown?.state]);
  const plan = plans.find(({ code }) => code === draft.plan) ?? plans[0];
  const settle = (next: Signup | null) => {
    forgetDraft();
    client.setQueryData(mineKey, next);
  };

  if (stage === "status" && shown)
    return (
      <SignUpFrame {...headline(shown)} aside={way}>
        <Standing
          request={shown}
          plan={plans.find(({ code }) => code === shown.planCode)}
          open={!!plan}
          onGo={go}
          onCancelled={() => settle(null)}
        />
      </SignUpFrame>
    );
  if (!plan)
    return (
      <SignUpFrame title={m.signup_closed()} description={m.signup_closed_about()} aside={way}>
        <Button asChild variant="primary" className="self-start">
          <a href="/sign-in">{m.entry_signin()}</a>
        </Button>
      </SignUpFrame>
    );
  if (stage === "form" && signIn)
    return (
      <SignUpFrame title={m.signup_signin()} description={m.signup_signin_about()}>
        <div className="grid justify-items-start gap-4">
          {signIn}
          <Button variant="ghost" onClick={() => go("estimate")}>
            {m.signup_back()}
          </Button>
        </div>
      </SignUpFrame>
    );
  if (stage === "form")
    return (
      <SignUpFrame title={m.signup_form()} description={m.signup_form_about()} aside={way}>
        <RequestForm
          plan={plan}
          draft={draft}
          request={shown?.state === "submitted" ? shown : undefined}
          onChange={setDraft}
          onBack={() => go("estimate")}
          onSent={(sent) => {
            go("status");
            settle(sent);
          }}
        />
      </SignUpFrame>
    );
  return (
    <SignUpFrame title={m.signup_title()} description={m.signup_about()} aside={way}>
      <EstimateStep plans={plans} draft={draft} onChange={setDraft} onNext={() => go("form")} />
    </SignUpFrame>
  );
}

/** Where the request stands, and what the person can still do while sign-up is open. */
function Standing({
  request,
  plan,
  open,
  onGo,
  onCancelled,
}: {
  request: Signup;
  plan: PublishedPlan | undefined;
  open: boolean;
  onGo: (next: Stage) => void;
  onCancelled: () => void;
}) {
  if (request.state !== "declined")
    return (
      <RequestStatus
        request={request}
        plan={plan}
        onEdit={open ? () => onGo("form") : undefined}
        onCancelled={onCancelled}
      />
    );
  return (
    open && (
      <Button variant="primary" className="self-start" onClick={() => onGo("estimate")}>
        {m.signup_again()}
      </Button>
    )
  );
}

function headline(request: Signup) {
  if (request.state === "accepted")
    return { title: m.signup_accepted(), description: m.signup_accepted_about() };
  if (request.state === "declined")
    return { title: m.signup_declined(), description: request.declineReason };
  return {
    title: m.signup_sent(),
    description: m.signup_sent_about({ phone: request.contact?.phone ?? "" }),
  };
}
