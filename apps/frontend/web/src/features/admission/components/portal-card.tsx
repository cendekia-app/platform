import type { AdmissionPortal } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Switch } from "@cendekia/ui/components/switch";
import { CopyIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { applyLink } from "~/lib/admission-paths";

import { onlineApi, onlineKeys } from "../hooks/online-api";
import { text } from "../model/form";

/** Whether families can apply online, and the link the school gives them. */
export function PortalCard({ unit, canChange }: { unit: string; canChange: boolean }) {
  const client = useQueryClient();
  const query = useQuery({
    queryKey: onlineKeys.portal(unit),
    queryFn: () => onlineApi.portal(unit),
  });
  const [changing, change] = useState(false);
  const portal = query.data;
  if (query.isError)
    return (
      <Card>
        <ErrorState title={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      </Card>
    );
  if (!portal) return null;
  const link = applyLink(window.location.origin, portal.address);
  const copy = () =>
    navigator.clipboard.writeText(link).then(
      () => toast.success(m.online_link_copied()),
      () => toast.error(m.online_link_not_copied()),
    );
  return (
    <Card>
      <div className="flex flex-col gap-4 p-5 text-sm sm:flex-row sm:items-center sm:justify-between">
        <div className="flex min-w-0 flex-col gap-1">
          <span className="flex flex-wrap items-center gap-2 font-medium">
            {m.online_page()}
            <Badge tone={portal.published ? "success" : "neutral"}>
              {portal.published ? m.online_page_open() : m.online_page_closed()}
            </Badge>
          </span>
          <span className="wrap-anywhere text-muted-foreground">
            {portal.address ? link : m.online_page_none()}
          </span>
        </div>
        <div className="flex shrink-0 flex-wrap gap-2">
          {portal.published && (
            <Button onClick={() => void copy()}>
              <CopyIcon aria-hidden />
              {m.online_link_copy()}
            </Button>
          )}
          {canChange && <Button onClick={() => change(true)}>{m.online_page_change()}</Button>}
        </div>
      </div>
      {changing && (
        <PortalSheet
          unit={unit}
          portal={portal}
          onSaved={(saved) => {
            change(false);
            toast.success(m.adm_saved());
            client.setQueryData(onlineKeys.portal(unit), saved);
          }}
          onClose={() => change(false)}
        />
      )}
    </Card>
  );
}

function PortalSheet({
  unit,
  portal,
  onSaved,
  onClose,
}: {
  unit: string;
  portal: AdmissionPortal;
  onSaved: (portal: AdmissionPortal) => void;
  onClose: () => void;
}) {
  const [published, publish] = useState(portal.published);
  const [address, setAddress] = useState(portal.address);
  return (
    <FormDialog
      title={m.online_page()}
      description={m.online_page_about()}
      submit={m.adm_save()}
      send={(_, form) => onlineApi.savePortal(unit, { address: text(form, "address"), published })}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field
            label={m.online_address()}
            hint={
              <span className="wrap-anywhere">
                {applyLink(window.location.origin, address || m.online_address_example())}
              </span>
            }
            error={errors.address}
          >
            <Input
              name="address"
              required
              maxLength={40}
              autoCapitalize="none"
              spellCheck={false}
              pattern="[a-z0-9][a-z0-9\-]{1,38}[a-z0-9]"
              title={m.online_address_invalid()}
              value={address}
              onChange={(event) => setAddress(event.target.value.trim().toLowerCase())}
            />
          </Field>
          {!!portal.address && address !== portal.address && (
            <output className="text-sm text-warning-ink">{m.online_address_moves()}</output>
          )}
          <label className="flex min-h-11 cursor-pointer items-center justify-between gap-4 rounded-lg bg-subtle px-4 py-3 text-sm">
            <span>{m.online_publish()}</span>
            <Switch
              checked={published}
              onCheckedChange={(on) => {
                changed();
                publish(on);
              }}
            />
          </label>
        </>
      )}
    </FormDialog>
  );
}
