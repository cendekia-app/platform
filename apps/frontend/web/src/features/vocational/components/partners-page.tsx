import type {
  VocationalPartner,
  VocationalPartners,
  VocationalVacancy,
} from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { HandshakeIcon, MegaphoneIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { shortPlainDay } from "~/lib/day-text";

import { keys, vocationalApi } from "../hooks/vocational-api";
import { partnerKinds } from "../model/partner-kinds";
import { partnerStanding, vacancyStanding } from "../model/standing";
import { PartnerSheet } from "./partner-sheet";
import { VacancySheet } from "./vacancy-sheet";

/** Where pupils can work, and the vacancies the partners offer (0066 FR-001, FR-002). */
export function PartnersPage({ unit, canManage }: { unit: string | null; canManage: boolean }) {
  return unit ? (
    <Partners key={unit} unit={unit} canManage={canManage} />
  ) : (
    <PickUnit title={m.nav_vocational_partners()} />
  );
}

type Asked =
  | { sheet: "partner"; partner?: VocationalPartner }
  | { sheet: "vacancy"; vacancy?: VocationalVacancy };

function Partners({ unit, canManage }: { unit: string; canManage: boolean }) {
  const client = useQueryClient();
  const [asked, ask] = useState<Asked>();
  const query = useQuery({
    queryKey: keys.partners(unit),
    queryFn: () => vocationalApi.partners(unit),
  });
  const empty = query.data?.items.length === 0;
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
    close();
  };
  const add = canManage && (
    <Button
      variant="primary"
      className="pointer-coarse:min-h-11"
      onClick={() => ask({ sheet: "partner" })}
    >
      <PlusIcon aria-hidden />
      {m.voc_partner_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.voc_partners_title()} actions={!empty && add} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<HandshakeIcon />}
                  title={m.voc_partners_none()}
                  description={canManage ? m.voc_partners_none_hint() : undefined}
                  action={add || undefined}
                />
              ) : undefined
            }
          >
            {({ items, today }) => (
              <PartnerList
                {...{ items, today }}
                onOpen={canManage ? (partner) => ask({ sheet: "partner", partner }) : undefined}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {query.data && !empty && (
        <Block>
          <Vacancies
            data={query.data}
            onOpen={canManage ? (vacancy) => ask({ sheet: "vacancy", vacancy }) : undefined}
          />
        </Block>
      )}
      {asked?.sheet === "partner" && (
        <PartnerSheet
          {...{ unit, partner: asked.partner }}
          onSaved={() => settle(m.voc_partner_saved())}
          onClose={close}
        />
      )}
      {asked?.sheet === "vacancy" && query.data && (
        <VacancySheet
          {...{ unit, vacancy: asked.vacancy }}
          partners={query.data.items}
          today={query.data.today}
          onSaved={() => settle(m.voc_vacancy_saved())}
          onClose={close}
        />
      )}
    </Page>
  );
}

const partnerColumns: DataColumn[] = [
  { label: m.voc_partner(), main: true },
  { label: m.voc_contact(), width: "w-44", hide: "@3xl" },
  { label: m.voc_agreement_until(), width: "w-44", hide: "@xl" },
  { label: m.lvo_status(), width: "w-36", align: "right", strong: true },
];

const PartnerList = ({
  items,
  today,
  onOpen,
}: {
  items: readonly VocationalPartner[];
  today: string;
  onOpen?: (partner: VocationalPartner) => void;
}) => (
  <DataList
    columns={partnerColumns}
    rows={items.map((partner) => {
      const { name, tone } = partnerStanding(partner, today);
      return {
        key: partner.id,
        onClick: onOpen && (() => onOpen(partner)),
        cells: [
          <span key="name" className="flex min-w-0 flex-col gap-0.5">
            {partner.name}
            <span className="font-normal text-muted-foreground">
              {partnerKinds[partner.kind]()}
            </span>
          </span>,
          partner.contact || "–",
          partner.agreementUntil ? shortPlainDay(partner.agreementUntil) : "–",
          <Badge key="standing" tone={tone}>
            {name()}
          </Badge>,
        ],
      };
    })}
  />
);

const vacancyColumns: DataColumn[] = [
  { label: m.voc_vacancy(), main: true },
  { label: m.pkl_vacancy_until(), width: "w-44", hide: "@xl" },
  { label: m.lvo_status(), width: "w-28", align: "right", strong: true },
];

function Vacancies({
  data: { items, vacancies, today },
  onOpen,
}: {
  data: VocationalPartners;
  onOpen?: (vacancy?: VocationalVacancy) => void;
}) {
  const named = new Map(items.map(({ id, name }) => [id, name]));
  const add = onOpen && items.some(({ archived }) => !archived) && (
    <Button className="pointer-coarse:min-h-11" onClick={() => onOpen()}>
      <PlusIcon aria-hidden />
      {m.voc_vacancy_add()}
    </Button>
  );
  return (
    <Card>
      <CardHeader
        icon={<MegaphoneIcon />}
        title={m.pkl_vacancies()}
        actions={vacancies.length > 0 && add}
      />
      {vacancies.length === 0 ? (
        <EmptyState
          title={m.voc_vacancies_none()}
          description={onOpen ? m.voc_vacancies_none_hint() : undefined}
          action={add || undefined}
        />
      ) : (
        <DataList
          columns={vacancyColumns}
          rows={vacancies.map((vacancy) => {
            const { name, tone } = vacancyStanding(vacancy, today);
            return {
              key: vacancy.id,
              onClick: onOpen && (() => onOpen(vacancy)),
              cells: [
                <span key="title" className="flex min-w-0 flex-col gap-0.5">
                  {vacancy.title}
                  <span className="font-normal text-muted-foreground">
                    {named.get(vacancy.partnerId)}
                  </span>
                </span>,
                shortPlainDay(vacancy.until),
                <Badge key="standing" tone={tone}>
                  {name()}
                </Badge>,
              ],
            };
          })}
        />
      )}
    </Card>
  );
}
