import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { ArchiveIcon, PlusIcon, TextboxIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import { typeText } from "../model/custom-field";
import type { CustomField } from "../model/settings-repository";
import { CustomFieldDialog } from "./custom-field-dialog";

type Entity = CustomField["entity"];
const maxActive = 30;

/** Fields the school adds to its pupils, guardians and staff (0010 UX-004). */
export function CustomFieldsPage({ canEdit }: { canEdit: boolean }) {
  const { settings } = useRepositories();
  const [unit] = useActiveUnit();
  const [entity, setEntity] = useState<Entity>("student");
  const [open, setOpen] = useState<CustomField | "new">();
  const query = useQuery({
    queryKey: ["settings", "fields", unit, entity],
    queryFn: () => settings.fields(unit!, entity),
    enabled: Boolean(unit),
  });
  const fields = query.data ?? [];
  const active = fields.filter((field) => field.active);
  const archived = fields.filter((field) => !field.active);
  const add = canEdit && active.length < maxActive && (
    <Button variant="primary" onClick={() => setOpen("new")}>
      <PlusIcon aria-hidden />
      {m.custom_add()}
    </Button>
  );
  const done = (text: string) => {
    toast.success(text);
    setOpen(undefined);
    void query.refetch();
  };
  return (
    <Page>
      <PageHeader title={m.nav_custom_fields()} actions={active.length > 0 && add} />
      <Block>
        <Segmented
          label={m.custom_for()}
          value={entity}
          onChange={setEntity}
          options={[
            { value: "student", label: m.custom_students() },
            { value: "guardian", label: m.custom_guardians() },
            { value: "staff", label: m.custom_staff() },
          ]}
        />
      </Block>
      <Block>
        <Card>
          <CardHeader icon={<TextboxIcon aria-hidden />} title={m.custom_in_use()} />
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              active.length === 0 && (
                <EmptyState
                  title={m.custom_empty()}
                  description={m.custom_empty_hint()}
                  action={add || undefined}
                />
              )
            }
          >
            {() => <Rows fields={active} onOpen={canEdit ? setOpen : undefined} />}
          </ListState>
        </Card>
      </Block>
      <Archive fields={archived} />
      {unit && open && (
        <CustomFieldDialog
          entity={entity}
          field={open === "new" ? undefined : open}
          existing={fields}
          unit={unit}
          settings={settings}
          onDone={done}
          onClose={() => setOpen(undefined)}
        />
      )}
    </Page>
  );
}

function Archive({ fields }: { fields: readonly CustomField[] }) {
  if (!fields.length) return null;
  return (
    <Block>
      <Card>
        <CardHeader
          icon={<ArchiveIcon aria-hidden />}
          title={m.custom_archived()}
          description={m.custom_archived_hint()}
        />
        <Rows fields={fields} onOpen={undefined} />
      </Card>
    </Block>
  );
}

function Rows({
  fields,
  onOpen,
}: {
  fields: readonly CustomField[];
  onOpen: ((field: CustomField) => void) | undefined;
}) {
  return (
    <DataList
      columns={[
        { label: m.custom_label(), main: true },
        { label: m.custom_type(), width: "w-32", strong: true },
        { label: m.custom_required(), width: "w-24", hide: "@xl", align: "right" },
      ]}
      rows={fields.map((field) => ({
        key: field.id,
        onClick: onOpen && (() => onOpen(field)),
        cells: [
          field.label,
          typeText[field.type](),
          field.required ? <Badge key="required">{m.custom_required()}</Badge> : null,
        ],
      }))}
    />
  );
}
