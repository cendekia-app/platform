import type { AdmissionPage, NewSubmission, OpenWave } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError, refusalOf } from "~/api/errors";
import { CodeCard } from "~/components/display/code-card";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { followLink } from "~/lib/admission-paths";

import { ownApplicationApi } from "../hooks/own-application-api";
import { familyForm } from "../model/form";
import { paperNames } from "../model/form-plan";
import { day, waveName } from "../model/intake";
import { stepName } from "../model/steps";
import { FamilyFields } from "./family-fields";
import { PublicFailure, PublicPage } from "./public-page";

/** A family applies to a school without an account (spec 0039). */
export function ApplyPage({ address }: { address: string }) {
  const page = useQuery({
    queryKey: ["admission", "page", address],
    queryFn: () => ownApplicationApi.page(address),
  });
  const [code, setCode] = useState<string>();
  if (code) return <Receipt code={code} />;
  if (page.isError)
    return refusalOf(page.error) === "not-found" ? (
      <PublicPage title={m.apply_no_page()} description={m.apply_no_page_about()} />
    ) : (
      <PublicPage title={m.apply_label()}>
        <PublicFailure text={errorMessage(page.error)} retry={() => void page.refetch()} />
      </PublicPage>
    );
  if (!page.data)
    return (
      <PublicPage title={m.apply_label()}>
        <Skeleton className="h-96" />
      </PublicPage>
    );
  const [first] = page.data.waves;
  if (!first)
    return (
      <PublicPage
        title={m.apply_title({ school: page.data.schoolName })}
        description={m.apply_no_wave()}
      />
    );
  return <ApplyForm address={address} page={page.data} first={first} onSent={setCode} />;
}

const waveFacts = (wave: OpenWave) =>
  `${m.adm_grade_year({ grade: wave.gradeLevel, year: wave.schoolYear })}. ${m.apply_until({ date: day(wave.endsOn) })}`;

function ApplyForm({
  address,
  page,
  first,
  onSent,
}: {
  address: string;
  page: AdmissionPage;
  first: OpenWave;
  onSent: (code: string) => void;
}) {
  const several = page.waves.length > 1;
  const [picked, pick] = useState(several ? undefined : first.id);
  const [consent, setConsent] = useState(false);
  const { errors, check, clear } = useFormCheck();
  const command = useCommand<FormData, { code: string }>({
    send: async (key, form) => {
      if (!picked) throw new FormError(m.apply_pick_wave());
      const body: NewSubmission = { intakeId: picked, ...familyForm(form), consent };
      if (!consent) throw new FormError(m.apply_consent_needed());
      return ownApplicationApi.start(address, key, body);
    },
    done: ({ code }) => onSent(code),
  });
  const changed = () => {
    clear();
    command.changed();
  };
  const wave = page.waves.find(({ id }) => id === picked);
  return (
    <PublicPage
      title={m.apply_title({ school: page.schoolName })}
      description={several ? undefined : `${waveName(first)}. ${waveFacts(first)}`}
    >
      <form
        autoComplete="off"
        noValidate
        onChange={changed}
        onSubmit={(event) => {
          event.preventDefault();
          if (check(event.currentTarget)) command.run(new FormData(event.currentTarget));
        }}
      >
        <fieldset disabled={command.busy} className="flex min-w-0 flex-col gap-6">
          {several && (
            <Field label={m.apply_wave()}>
              <ChoiceGroup
                value={picked ?? ""}
                onValueChange={(id) => {
                  changed();
                  pick(id);
                }}
              >
                {page.waves.map((option) => (
                  <ChoiceItem key={option.id} value={option.id}>
                    <span className="block font-medium">{waveName(option)}</span>
                    <span className="block text-muted-foreground">{waveFacts(option)}</span>
                  </ChoiceItem>
                ))}
              </ChoiceGroup>
            </Field>
          )}
          {wave?.information && (
            <p className="rounded-lg bg-subtle px-4 py-3 text-sm wrap-anywhere whitespace-pre-line">
              {wave.information}
            </p>
          )}
          <FamilyFields errors={errors} changed={changed} />
          {!!wave?.steps.length && (
            <p className="text-sm text-muted-foreground">
              {m.apply_steps_ahead({ steps: wave.steps.map(stepName).join(", ") })}
            </p>
          )}
          {!!wave?.documents.length && (
            <p className="text-sm text-muted-foreground">
              {m.apply_photos_later({
                documents: paperNames(wave.documents, wave.ownPapers),
              })}
            </p>
          )}
          <label className="flex min-h-11 cursor-pointer items-start gap-2.5 rounded-lg bg-subtle px-4 py-3 text-sm">
            <Checkbox
              className="mt-0.5"
              checked={consent}
              onCheckedChange={(on) => {
                changed();
                setConsent(on === true);
              }}
            />
            {m.apply_consent({ school: page.schoolName })}
          </label>
        </fieldset>
        <Failure text={command.failure} />
        <Button
          type="submit"
          variant="primary"
          className="mt-6 w-full sm:w-auto"
          loading={command.busy}
        >
          {m.apply_save_next()}
        </Button>
      </form>
    </PublicPage>
  );
}

function Receipt({ code }: { code: string }) {
  return (
    <PublicPage title={m.apply_started()} description={m.apply_code_keep()}>
      <CodeCard code={code} />
      <Button asChild variant="primary" className="w-full sm:w-auto sm:justify-self-start">
        <a href={followLink(code)}>{m.apply_continue()}</a>
      </Button>
    </PublicPage>
  );
}
