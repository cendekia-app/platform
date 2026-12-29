import type { AdmissionPage, NewSubmission, OpenWave } from "@cendekia/api-client/admission";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError, refusalOf } from "~/api/errors";
import { CodeCard } from "~/components/display/code-card";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { followLink } from "~/lib/admission-paths";
import { InLanguage } from "~/lib/page-language";

import { ownApplicationApi } from "../hooks/own-application-api";
import { familyForm } from "../model/form";
import { paperNames } from "../model/form-plan";
import { waveName } from "../model/intake";
import { stepName } from "../model/steps";
import { FamilyFields } from "./family-fields";
import { PublicFailure, PublicPage } from "./public-page";

/** A family applies to a school without an account (spec 0039), in the language of the wave (0059 FR-009). */
export function ApplyPage({ address }: { address: string }) {
  const page = useQuery({
    queryKey: ["admission", "page", address],
    queryFn: () => ownApplicationApi.page(address),
  });
  const [picked, pick] = useState<string>();
  const [code, setCode] = useState<string>();
  const waves = page.data?.waves ?? [];
  const wave = waves.length === 1 ? waves[0] : waves.find(({ id }) => id === picked);
  const all = waves.length > 0 && waves.every(({ language }) => language === "en");
  return (
    <InLanguage language={wave?.language ?? (all ? "en" : undefined)}>
      {code ? (
        <Receipt code={code} />
      ) : page.data?.waves.length ? (
        <ApplyForm {...{ address, wave, pick }} page={page.data} onSent={setCode} />
      ) : (
        <NoForm page={page} />
      )}
    </InLanguage>
  );
}

/** What stands there while there is no form to fill in. */
function NoForm({ page }: { page: UseQueryResult<AdmissionPage> }) {
  if (page.data)
    return (
      <PublicPage
        title={m.apply_title({ school: page.data.schoolName })}
        description={m.apply_no_wave()}
      />
    );
  if (page.isError && refusalOf(page.error) === "not-found")
    return <PublicPage title={m.apply_no_page()} description={m.apply_no_page_about()} />;
  return (
    <PublicPage title={m.apply_label()}>
      {page.isError ? (
        <PublicFailure text={errorMessage(page.error)} retry={() => void page.refetch()} />
      ) : (
        <Skeleton className="h-96" />
      )}
    </PublicPage>
  );
}

const waveFacts = (wave: OpenWave) =>
  `${m.adm_grade_year({ grade: wave.gradeLevel, year: wave.schoolYear })}. ${m.apply_until({ date: formatDate(wave.endsOn) })}`;

function ApplyForm({
  address,
  page,
  wave,
  pick,
  onSent,
}: {
  address: string;
  page: AdmissionPage;
  /** The one the family chose, or the only one. */
  wave: OpenWave | undefined;
  pick: (id: string) => void;
  onSent: (code: string) => void;
}) {
  const several = page.waves.length > 1;
  const [consent, setConsent] = useState(false);
  const { errors, check, clear } = useFormCheck();
  const command = useCommand<FormData, { code: string }>({
    send: async (key, form) => {
      if (!wave) throw new FormError(m.apply_pick_wave());
      const body: NewSubmission = { intakeId: wave.id, ...familyForm(form), consent };
      if (!consent) throw new FormError(m.apply_consent_needed());
      return ownApplicationApi.start(address, key, body);
    },
    done: ({ code }) => onSent(code),
  });
  const changed = () => {
    clear();
    command.changed();
  };
  return (
    <PublicPage
      title={m.apply_title({ school: page.schoolName })}
      description={several || !wave ? undefined : `${waveName(wave)}. ${waveFacts(wave)}`}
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
                value={wave?.id ?? ""}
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
