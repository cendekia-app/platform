import type { PublishedPlan, Signup } from "@cendekia/api-client/billing";
import { levelInfo } from "@cendekia/core/organization";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { ClipboardTextIcon, PathIcon } from "@phosphor-icons/react";
import { type ComponentProps, type ReactNode, useState } from "react";
import { toast } from "sonner";

import { Steps } from "~/components/display/steps";
import { AskDialog } from "~/components/forms/ask-dialog";

import { signUpApi } from "../hooks/sign-up-api";
import { needLabel } from "../model/needs";

/** What became of a request, and what happens next (spec 0052 UX-002). */
export function RequestStatus({
  request,
  plan,
  onEdit,
  onCancelled,
}: {
  request: Signup;
  plan: PublishedPlan | undefined;
  /** Absent while sign-up is closed: a request can then be cancelled but not changed. */
  onEdit?: (() => void) | undefined;
  onCancelled: () => void;
}) {
  const [asking, setAsking] = useState(false);
  return (
    <div className="grid items-start gap-4 lg:grid-cols-[22rem_minmax(0,1fr)] lg:gap-6">
      <Card>
        <CardHeader icon={<PathIcon />} title={m.signup_progress()} />
        <CardBody>
          <Steps orientation="vertical" items={stepsOf(request)} />
        </CardBody>
      </Card>
      <Card>
        <CardHeader icon={<ClipboardTextIcon />} title={m.signup_request()} />
        <CardBody>
          <dl className="grid gap-4 text-sm sm:grid-cols-2">
            <Fact label={m.signup_foundation()}>{request.foundationName}</Fact>
            <Fact label={m.signup_plan()}>{plan?.name ?? request.planCode}</Fact>
            <Fact label={m.signup_schools()} className="sm:col-span-2">
              <ul className="grid gap-2">
                {request.units.map((unit) => (
                  <li
                    key={unit.npsn ?? unit.nsm}
                    className="flex flex-wrap justify-between gap-x-4"
                  >
                    <span className="min-w-0 font-medium">{unit.name}</span>
                    <span className="text-muted-foreground tabular">
                      {m.signup_line({
                        level: levelInfo(unit.level).label,
                        students: formatNumber(unit.students),
                      })}
                    </span>
                  </li>
                ))}
              </ul>
            </Fact>
            <Fact label={m.signup_needs()} className="sm:col-span-2">
              {request.modules.map(needLabel).join(", ")}
            </Fact>
            {request.contact && (
              <Fact label={m.signup_contact()} className="sm:col-span-2">
                {request.contact.name}, {request.contact.role}
                <span className="block text-muted-foreground tabular">
                  {request.contact.phone}
                  <span className="block break-all">{request.contact.email}</span>
                </span>
              </Fact>
            )}
            {request.note && (
              <Fact label={m.signup_note()} className="sm:col-span-2">
                {request.note}
              </Fact>
            )}
          </dl>
        </CardBody>
        {request.state === "submitted" && (
          <CardFooter actions>
            {onEdit && <Button onClick={onEdit}>{m.signup_edit()}</Button>}
            <Button variant="ghost" onClick={() => setAsking(true)}>
              {m.signup_cancel()}
            </Button>
          </CardFooter>
        )}
      </Card>
      {asking && (
        <AskDialog
          title={m.signup_cancel_ask()}
          about={m.signup_cancel_about()}
          action={m.signup_cancel()}
          send={() => signUpApi.cancel()}
          onDone={() => {
            toast.success(m.signup_cancelled());
            onCancelled();
          }}
          onClose={() => setAsking(false)}
        />
      )}
    </div>
  );
}

function stepsOf(request: Signup): ComponentProps<typeof Steps>["items"] {
  const accepted = request.state === "accepted";
  return [
    {
      label: m.signup_step_sent(),
      sub: formatDate(new Date(request.submittedAt)),
      state: "done",
    },
    {
      label: m.signup_step_check(),
      sub: request.decidedAt && formatDate(new Date(request.decidedAt)),
      state: accepted ? "done" : "now",
    },
    { label: m.signup_step_prepare(), state: accepted ? "now" : "next" },
    { label: m.signup_step_invite(), state: "next" },
  ];
}

function Fact({
  label,
  className,
  children,
}: {
  label: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <div className={className}>
      <dt className="mb-1 text-muted-foreground">{label}</dt>
      <dd>{children}</dd>
    </div>
  );
}
