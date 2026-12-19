import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import { useState } from "react";
import { toast } from "sonner";

import { Block, Page, PageHeader } from "~/components/page/page";

import { useNow } from "../hooks/use-now";
import { useSupportGrantChanges, useSupportGrants } from "../hooks/use-support-grants";
import { activeGrant, remainingText, type SupportGrantForm } from "../model/support-grant";
import { supportRefusal, type SupportRefusal } from "../model/support-refusal";
import { RevokeSupportDialog } from "./revoke-support-dialog";
import { SupportGrantFormFields } from "./support-grant-form";

/** "Akses dukungan Cendekia": the grant in force with its remaining time, a form to grant one, and Cabut (UX-003). */
export function SupportAccessPage({ canWrite }: { canWrite: boolean }) {
  const grants = useSupportGrants();
  const { grant, revoke } = useSupportGrantChanges();
  const now = useNow();
  const [confirming, setConfirming] = useState(false);
  const [refusal, setRefusal] = useState<SupportRefusal | null>(null);
  const current = grants.data ? activeGrant(grants.data, now) : null;

  const give = (form: SupportGrantForm) => {
    setRefusal(null);
    grant.mutate(
      { form, key: crypto.randomUUID() },
      {
        onSuccess: () => toast.success(m.access_support_granted()),
        onError: (error) => setRefusal(supportRefusal(error)),
      },
    );
  };
  const take = (id: string) => {
    revoke.mutate(id, {
      onSuccess: () => {
        toast.success(m.access_support_revoked());
        setConfirming(false);
        setRefusal(null);
      },
      onError: (error) => setRefusal(supportRefusal(error)),
    });
  };

  return (
    <Page>
      <PageHeader title={m.access_support_title()} />
      <Block className="grid max-w-2xl gap-4">
        <p className="text-sm text-muted-foreground">{m.access_support_intro()}</p>
        {grants.isPending ? (
          <Card>
            <ListLoading columns={2} />
          </Card>
        ) : grants.isError ? (
          <Card>
            <ListError onRetry={() => void grants.refetch()} />
          </Card>
        ) : current ? (
          <Card>
            <CardHeader
              title={m.access_support_active_title()}
              actions={
                canWrite && (
                  <Button
                    variant="danger"
                    onClick={() => {
                      setRefusal(null);
                      setConfirming(true);
                    }}
                  >
                    {m.access_support_revoke()}
                  </Button>
                )
              }
            />
            <div className="flex flex-col gap-2 text-sm">
              <div className="flex flex-wrap items-center gap-2">
                <Badge tone="warning">{remainingText(current.expiresAt, now)}</Badge>
                <Badge>
                  {current.level === "write"
                    ? m.access_support_level_write()
                    : m.access_support_level_read()}
                </Badge>
              </div>
              <p>{current.reason}</p>
              <p className="text-muted-foreground">
                {m.access_support_until({ time: formatDateTime(current.expiresAt) })}
              </p>
            </div>
          </Card>
        ) : (
          <Card>
            <p className="text-sm text-muted-foreground">{m.access_support_none()}</p>
          </Card>
        )}
        {canWrite && !current && grants.isSuccess && (
          <Card>
            <CardHeader title={m.access_support_form_title()} />
            <SupportGrantFormFields saving={grant.isPending} refusal={refusal} onSubmit={give} />
          </Card>
        )}
      </Block>
      {confirming && current && (
        <RevokeSupportDialog
          revoking={revoke.isPending}
          refusal={refusal}
          onConfirm={() => take(current.id)}
          onClose={() => {
            setConfirming(false);
            setRefusal(null);
          }}
        />
      )}
    </Page>
  );
}
