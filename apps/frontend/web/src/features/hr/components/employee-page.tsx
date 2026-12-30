import type { Employee, StaffContract } from "@cendekia/api-client/hr";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { IdentificationCardIcon, PencilSimpleIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";

import { hrApi, keys } from "../hooks/hr-api";
import { educationLabel, positionsOf, statusLabel } from "../model/employee";
import { CredentialsCard } from "./credentials-card";
import { EndPaperSheet } from "./end-paper-sheet";
import { PaperSheet } from "./paper-sheet";
import { PaperDetail, PapersCard } from "./papers-card";
import { TermsSheet } from "./terms-sheet";

type Props = { unit: string; canEdit: boolean; onBack: () => void };

/** The file of one person: the terms they work on, and their contracts and decrees. */
export function EmployeePage({ id, ...props }: Props & { id: string }) {
  const { unit, onBack } = props;
  const query = useQuery({
    queryKey: keys.employee(unit, id),
    queryFn: () => hrApi.employee(unit, id),
    // A colleague's file leaves memory with the screen.
    gcTime: 0,
  });
  if (query.data)
    return <Opened one={query.data} {...props} onReload={() => void query.refetch()} />;
  return <LoadingPage query={query} title={m.hr_person()} back={m.hr_back()} onBack={onBack} />;
}

type Asking = { what: "terms" | "add" } | { what: "paper" | "edit" | "end"; paper: StaffContract };
const personIcon = <IdentificationCardIcon />;

function Opened({
  one,
  unit,
  canEdit,
  onBack,
  onReload,
}: Props & { one: Employee; onReload: () => void }) {
  const client = useQueryClient();
  const [asking, ask] = useState<Asking>();
  const saved = (message: () => string) => (next: Employee) => {
    client.setQueryData(keys.employee(unit, one.staffId), next);
    void client.invalidateQueries({ queryKey: keys.employees(unit) });
    ask(undefined);
    toast.success(message());
  };
  const close = () => ask(undefined);
  // A refused change may mean that somebody else changed the file.
  const cancel = () => {
    close();
    onReload();
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.hr_back()} onBack={onBack}>
            {one.name}
          </BackTitle>
        }
        actions={
          canEdit && (
            <>
              <Button onClick={() => ask({ what: "terms" })}>
                <PencilSimpleIcon aria-hidden />
                {m.hr_edit_terms()}
              </Button>
              <Button variant="primary" onClick={() => ask({ what: "add" })}>
                <PlusIcon aria-hidden />
                {m.hr_add_paper()}
              </Button>
            </>
          )
        }
      />
      {one.overLimit && (
        <Notice tone="warning" title={m.hr_over_limit()}>
          {m.hr_over_limit_hint()}
        </Notice>
      )}
      <Block className="grid items-start gap-3 lg:grid-cols-[2fr_1fr]">
        <PapersCard
          className="order-last lg:order-first"
          papers={one.contracts}
          inForce={one.contract?.id}
          onOpen={(paper) => ask({ what: "paper", paper })}
        />
        <Terms one={one} />
      </Block>
      <CredentialsCard key={unit} unit={unit} staffId={one.staffId} canEdit={canEdit} />
      {asking?.what === "terms" && (
        <TermsSheet {...{ unit, one }} onSaved={saved(m.hr_terms_saved)} onClose={cancel} />
      )}
      {asking?.what === "add" && (
        <PaperSheet
          {...{ unit, staffId: one.staffId }}
          onSaved={saved(m.hr_paper_added)}
          onClose={cancel}
        />
      )}
      {asking?.what === "paper" && (
        <PaperDetail
          {...{ paper: asking.paper, canEdit }}
          onEdit={() => ask({ ...asking, what: "edit" })}
          onEnd={() => ask({ ...asking, what: "end" })}
          onClose={close}
        />
      )}
      {asking?.what === "edit" && (
        <PaperSheet
          {...{ unit, staffId: one.staffId, paper: asking.paper }}
          onSaved={saved(m.hr_paper_saved)}
          onClose={cancel}
        />
      )}
      {asking?.what === "end" && (
        <EndPaperSheet
          {...{ unit, paper: asking.paper }}
          onSaved={saved(m.hr_ended)}
          onClose={cancel}
        />
      )}
    </Page>
  );
}

function Terms({ one }: { one: Employee }) {
  const { employment } = one;
  return (
    <Card>
      <CardHeader icon={personIcon} title={m.hr_terms()} />
      <CardBody>
        <Facts
          items={[
            { label: m.hr_positions(), value: positionsOf(one) },
            {
              label: m.hr_status(),
              value: employment ? statusLabel[employment.status]() : m.hr_not_filled(),
            },
            {
              label: m.hr_joined_on(),
              value: employment?.joinedOn ? formatDate(employment.joinedOn) : "–",
            },
            {
              label: m.hr_education(),
              value: employment?.education ? educationLabel[employment.education]() : "–",
            },
            {
              label: m.hr_certified_short(),
              value: employment ? (employment.certified ? m.hr_yes() : m.hr_no()) : "–",
            },
          ]}
        />
      </CardBody>
    </Card>
  );
}
