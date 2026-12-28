import type { StudentStatus, StudentSummary } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, NameCell } from "@cendekia/ui/components/data-list";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { PrinterIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { DirectoryCard } from "~/components/directory/directory-card";
import { usePrivateList } from "~/components/directory/use-private-list";
import { PaperPreview, PrintJob } from "~/components/documents/paper";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";
import { PickUnit } from "~/components/states/pick-unit";
import { useLetterhead } from "~/hooks/use-letterhead";

import { keys, officeApi } from "../hooks/office-api";
import { RegisterPaper } from "./register-paper";

const statuses: Record<StudentStatus, () => string> = {
  active: m.enrol_active,
  graduated: m.student_graduated,
  transferred_out: m.student_moved,
  withdrawn: m.student_withdrawn,
};
const statusOf = (value: string) =>
  (Object.keys(statuses) as StudentStatus[]).find((status) => status === value) ?? "active";

/** The master register: find a pupil, read or print their page (spec 0043). `murid` is the page that is open. */
export function RegisterPage({ unit, biodata }: { unit: string | null; biodata: boolean }) {
  if (!unit) return <PickUnit title={m.nav_master_register()} />;
  return <Register key={unit} unit={unit} biodata={biodata} />;
}

function Register({ unit, biodata }: { unit: string; biodata: boolean }) {
  const [id, open] = useQueryState("murid", parseAsString.withOptions({ history: "push" }));
  const list = usePrivateList();
  const [status, setStatus] = useState<StudentStatus>("active");
  const query = useQuery({
    queryKey: [...keys.pupils(unit), status, list.token],
    queryFn: () => officeApi.pupils(unit, list.term, status, list.cursor),
    enabled: !id,
    gcTime: 0,
  });
  if (id)
    return <PupilRegister key={id} {...{ unit, id, biodata }} onBack={() => void open(null)} />;
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_master_register()} />
      <Block>
        <DirectoryCard<StudentSummary>
          list={list}
          query={query}
          explain={errorMessage}
          placeholder={m.enrol_search()}
          filters={
            <Select
              aria-label={m.student_status()}
              className="w-44"
              options={Object.entries(statuses).map(([value, label]) => ({
                value,
                label: label(),
              }))}
              value={status}
              onValueChange={(value) => {
                setStatus(statusOf(value));
                list.restart();
              }}
            />
          }
          empty={{ title: m.pupil_no_results() }}
        >
          {(items) => (
            <DataList
              columns={[
                { label: m.staff_name(), main: true },
                { label: m.pupil_nis(), width: "w-28", strong: true },
              ]}
              rows={items.map((one) => ({
                key: one.id,
                onClick: () => void open(one.id),
                cells: [<NameCell key="name" name={one.fullName} />, one.nis ?? "–"],
              }))}
            />
          )}
        </DirectoryCard>
      </Block>
    </Page>
  );
}

function PupilRegister({
  unit,
  id,
  biodata,
  onBack,
}: {
  unit: string;
  id: string;
  /** The school keeps the long biodata and the person may read it. */
  biodata: boolean;
  onBack: () => void;
}) {
  const query = useQuery({
    queryKey: keys.register(unit, id, biodata),
    queryFn: () => officeApi.register(unit, id, biodata),
    // A child's record leaves memory with the screen.
    gcTime: 0,
  });
  const school = useLetterhead(unit);
  const [printing, print] = useState(false);
  if (!query.data || !school.data)
    return (
      <LoadingPage
        query={query.data ? school : query}
        title={m.nav_master_register()}
        back={m.ofc_register_back()}
        onBack={onBack}
      />
    );
  const paper = <RegisterPaper school={school.data} record={query.data} />;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.ofc_register_back()} onBack={onBack}>
            {query.data.pupil.fullName}
          </BackTitle>
        }
        actions={
          <Button variant="primary" onClick={() => print(true)}>
            <PrinterIcon aria-hidden />
            {m.ofc_print()}
          </Button>
        }
      />
      <Block>
        <Card>
          <div className="bg-muted p-3 sm:p-6">
            <PaperPreview>{paper}</PaperPreview>
          </div>
        </Card>
      </Block>
      {printing && <PrintJob onDone={() => print(false)}>{paper}</PrintJob>}
    </Page>
  );
}
