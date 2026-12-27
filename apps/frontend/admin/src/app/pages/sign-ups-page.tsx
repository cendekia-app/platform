import { m } from "@cendekia/i18n/messages";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useState } from "react";

import { AgreementForm } from "~/features/agreements/components/agreement-form";
import { UnitForm, type UnitDraft } from "~/features/foundations/components/unit-form";
import { SignUpList } from "~/features/sign-ups/components/sign-up-list";
import { SignUpSheet, type StepForm } from "~/features/sign-ups/components/sign-up-sheet";
import { studentsOf } from "~/features/sign-ups/model/preparation";
import { useInstitutions } from "~/lib/use-institutions";

/** Schools that ask to join: decide, then prepare them with the same forms the foundation's page uses (spec 0052). */
export function SignUpsPage() {
  const [open, setOpen] = useState<string>();
  return (
    <Page>
      <PageHeader title={m.console_signups()} />
      <Block>
        <SignUpList onOpen={setOpen} />
      </Block>
      {open && <SignUpSheet id={open} stepForm={stepForm} onClose={() => setOpen(undefined)} />}
    </Page>
  );
}

const stepForm: StepForm = (step, request, onClose) => {
  const { foundationId } = request;
  if (!foundationId) return null;
  if (step.kind === "agreement")
    return (
      <AgreementForm
        foundation={foundationId}
        draft={{ planCode: request.planCode, studentQuota: studentsOf(request.units) }}
        onClose={onClose}
      />
    );
  return <AskedUnitForm foundation={foundationId} draft={step.asked} onClose={onClose} />;
};

function AskedUnitForm({
  foundation,
  draft,
  onClose,
}: {
  foundation: string;
  draft: UnitDraft;
  onClose: () => void;
}) {
  const { data } = useInstitutions(foundation);
  const first = data?.[0];
  return (
    first && <UnitForm institution={first.id} institutions={data} draft={draft} onClose={onClose} />
  );
}
