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
import { applyLink, centralLink } from "~/lib/admission-paths";

import { centralApi, centralKeys } from "../hooks/central-api";
import { onlineApi, onlineKeys } from "../hooks/online-api";
import { text } from "../model/form";

/** A page for families: where it is and whether they can open it. */
type Settings = { address: string; published: boolean; name?: string };

/** One kind of public page: what it is called, where it lives and how it is kept. */
type PageKind = {
  title: string;
  about: string;
  /** What families can do once the page is open, shown while it has no address. */
  none: string;
  example: string;
  linkOf: (origin: string, address: string) => string;
  /** The page carries a name of its own, not that of the school. */
  named?: boolean;
  queryKey: readonly string[];
  read: () => Promise<Settings>;
  save: (page: Required<Settings>) => Promise<Settings>;
};

/** Whether families can apply online, and the link the school gives them. */
export function PortalCard({ unit, canChange }: { unit: string; canChange: boolean }) {
  return (
    <PageCard
      canChange={canChange}
      kind={{
        title: m.online_page(),
        about: m.online_page_about(),
        none: m.online_page_none(),
        example: m.online_address_example(),
        linkOf: applyLink,
        queryKey: onlineKeys.portal(unit),
        read: () => onlineApi.portal(unit),
        save: ({ address, published }) => onlineApi.savePortal(unit, { address, published }),
      }}
    />
  );
}

/** The page that shows every school of the foundation, kept by its office (spec 0057 FR-002). */
export function CentralPageCard({ unit, canChange }: { unit: string; canChange: boolean }) {
  return (
    <PageCard
      canChange={canChange}
      kind={{
        title: m.central_page(),
        about: m.central_page_about(),
        none: m.central_page_none(),
        example: m.central_page_example(),
        linkOf: centralLink,
        named: true,
        queryKey: centralKeys.page(unit),
        read: () => centralApi.page(unit),
        save: (page) => centralApi.savePage(unit, page),
      }}
    />
  );
}

function PageCard({ kind, canChange }: { kind: PageKind; canChange: boolean }) {
  const client = useQueryClient();
  const query = useQuery({ queryKey: kind.queryKey, queryFn: kind.read });
  const [changing, change] = useState(false);
  const page = query.data;
  if (query.isError)
    return (
      <Card>
        <ErrorState title={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      </Card>
    );
  if (!page) return null;
  const link = kind.linkOf(window.location.origin, page.address);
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
            {page.name || kind.title}
            <Badge tone={page.published ? "success" : "neutral"}>
              {page.published ? m.online_page_open() : m.online_page_closed()}
            </Badge>
          </span>
          <span className="wrap-anywhere text-muted-foreground">
            {page.address ? link : kind.none}
          </span>
        </div>
        <div className="flex shrink-0 flex-wrap gap-2">
          {page.published && (
            <Button onClick={() => void copy()}>
              <CopyIcon aria-hidden />
              {m.online_link_copy()}
            </Button>
          )}
          {canChange && <Button onClick={() => change(true)}>{m.online_page_change()}</Button>}
        </div>
      </div>
      {changing && (
        <PageDialog
          kind={kind}
          page={page}
          onSaved={(saved) => {
            change(false);
            toast.success(m.adm_saved());
            client.setQueryData(kind.queryKey, saved);
          }}
          onClose={() => change(false)}
        />
      )}
    </Card>
  );
}

function PageDialog({
  kind,
  page,
  onSaved,
  onClose,
}: {
  kind: PageKind;
  page: Settings;
  onSaved: (page: Settings) => void;
  onClose: () => void;
}) {
  const [published, publish] = useState(page.published);
  const [address, setAddress] = useState(page.address);
  return (
    <FormDialog
      title={kind.title}
      description={kind.about}
      submit={m.adm_save()}
      send={(_, form) =>
        kind.save({ address: text(form, "address"), name: text(form, "name"), published })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {kind.named && (
            <Field label={m.central_page_name()} error={errors.name}>
              <Input
                name="name"
                required
                maxLength={120}
                placeholder={m.central_page_name_example()}
                defaultValue={page.name}
              />
            </Field>
          )}
          <Field
            label={m.online_address()}
            hint={
              <span className="wrap-anywhere">
                {kind.linkOf(window.location.origin, address || kind.example)}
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
          {!!page.address && address !== page.address && (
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
