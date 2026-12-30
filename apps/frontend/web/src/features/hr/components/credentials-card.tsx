import type { StaffCredential } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Page, PageHeader } from "@cendekia/ui/components/page";
import { IdentificationCardIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { PickUnit } from "~/components/states/pick-unit";

import { hrApi, keys } from "../hooks/hr-api";
import { credentialLabel } from "../model/credentials";
import { educationLabel } from "../model/employee";
import { period } from "../model/period";
import { CredentialSheet } from "./credential-sheet";

export function OwnCredentialsPage({ unit }: { unit: string | null }) {
  if (!unit) return <PickUnit title={m.hr_my_credentials()} />;
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.hr_my_credentials()} />
      <CredentialsCard key={unit} unit={unit} canEdit={false} />
    </Page>
  );
}

export function CredentialsCard({
  unit,
  staffId,
  canEdit,
}: {
  unit: string;
  staffId?: string;
  canEdit: boolean;
}) {
  const client = useQueryClient();
  const [edit, setEdit] = useState<StaffCredential | "new">();
  const query = useQuery({
    queryKey: ["hr", unit, "credentials", staffId],
    queryFn: () => hrApi.credentials(unit, staffId),
    gcTime: 0,
    staleTime: 0,
  });
  return (
    <Card>
      <CardHeader icon={<IdentificationCardIcon />} title={m.hr_credentials()} />
      <ListState query={query} explain={errorMessage}>
        {({ items, education, certified }) => (
          <CardBody>
            {!staffId && (
              <Facts
                items={[
                  {
                    label: m.hr_education(),
                    value: education ? educationLabel[education]() : m.hr_not_filled(),
                  },
                  {
                    label: m.hr_certified_short(),
                    value:
                      certified === undefined
                        ? m.hr_not_filled()
                        : certified
                          ? m.hr_yes()
                          : m.hr_no(),
                  },
                ]}
              />
            )}
            {items.length === 0 && <p className="py-3 text-sm">{m.hr_no_credentials()}</p>}
            <ul className="divide-y">
              {items.map((r) => (
                <li key={r.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                  <div>
                    <strong>{credentialLabel[r.kind]()}</strong>
                    <p className="text-sm">{period(r.startsOn, r.endsOn)}</p>
                    {r.masked ? (
                      <Membership key={r.version} record={r} unit={unit} />
                    ) : (
                      <p>{r.superiorName ?? m.hr_not_filled()}</p>
                    )}
                  </div>
                  {canEdit && <Button onClick={() => setEdit(r)}>{m.hr_correct()}</Button>}
                </li>
              ))}
            </ul>
            {canEdit && <Button onClick={() => setEdit("new")}>{m.hr_add_credential()}</Button>}
          </CardBody>
        )}
      </ListState>
      {edit && staffId && (
        <CredentialSheet
          unit={unit}
          staffId={staffId}
          record={edit === "new" ? undefined : edit}
          onClose={() => {
            setEdit(undefined);
            void query.refetch();
          }}
          onSaved={() => {
            setEdit(undefined);
            void client.invalidateQueries({ queryKey: keys.all(unit) });
            toast.success(m.hr_credential_saved());
          }}
        />
      )}
    </Card>
  );
}

// A full number lives only in this row until hidden. Each reveal goes to the audited endpoint.
function Membership({ unit, record }: { unit: string; record: StaffCredential }) {
  const [number, show] = useState<string>();
  const [busy, wait] = useState(false);
  async function toggle() {
    if (number) {
      show(undefined);
      return;
    }
    wait(true);
    try {
      show((await hrApi.number(unit, record.id)).number);
    } catch (err) {
      toast.error(errorMessage(err));
    } finally {
      wait(false);
    }
  }
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span>{number ?? record.masked}</span>
      <Button disabled={busy} aria-busy={busy} onClick={() => void toggle()}>
        {number ? m.hr_hide_number() : m.hr_reveal()}
      </Button>
    </div>
  );
}
