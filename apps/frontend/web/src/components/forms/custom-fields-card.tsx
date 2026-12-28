import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { TextboxIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { type CustomEntity, customFields, saveCustomFields } from "~/api/custom-fields";
import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { answered, formAnswers } from "~/lib/biodata";

import { AnswerFields } from "./answer-fields";
import { FormDialog } from "./form-sheet";

type Props = { unit: string; entity: CustomEntity; id: string; canEdit: boolean };

/** What a record holds in the fields the school added. A school that added none never sees this card. */
export function CustomFieldsCard({ unit, entity, id, canEdit }: Props) {
  const [editing, edit] = useState(false);
  const query = useQuery({
    queryKey: ["custom-fields", unit, entity, id],
    queryFn: () => customFields(unit, entity, id),
    gcTime: 0,
    // A refocus must not record another read.
    staleTime: Infinity,
  });
  if (query.isPending || query.data?.fields.length === 0) return null;
  const filled = query.data ? answered(query.data) : [];
  return (
    <Card>
      <CardHeader
        icon={<TextboxIcon />}
        title={m.custom_card()}
        actions={
          canEdit &&
          query.data && (
            <Button
              size="sm"
              aria-label={m.bio_action_of({
                action: filled.length ? m.bio_edit() : m.bio_fill(),
                part: m.custom_card(),
              })}
              onClick={() => edit(true)}
            >
              {filled.length ? m.bio_edit() : m.bio_fill()}
            </Button>
          )
        }
      />
      <ListState query={query} explain={errorMessage}>
        {() => (
          <CardBody>
            {filled.length ? (
              <Facts items={filled} />
            ) : (
              <p className="text-sm text-muted-foreground">{m.bio_empty()}</p>
            )}
          </CardBody>
        )}
      </ListState>
      {editing && query.data && (
        <FormDialog
          wide
          title={m.custom_card()}
          submit={m.period_save()}
          send={(_, form) =>
            saveCustomFields(
              unit,
              entity,
              id,
              query.data.version,
              formAnswers(query.data.fields, form),
            )
          }
          onSaved={() => {
            edit(false);
            toast.success(m.bio_saved({ part: m.custom_card() }));
            void query.refetch();
          }}
          onClose={() => edit(false)}
        >
          {(errors, changed) => (
            <AnswerFields
              complete
              part={{ key: "custom", fields: query.data.fields, answers: query.data.answers }}
              {...{ errors, changed }}
            />
          )}
        </FormDialog>
      )}
    </Card>
  );
}
