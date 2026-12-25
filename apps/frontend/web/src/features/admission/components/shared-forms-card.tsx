import type { SharedForm } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Switch } from "@cendekia/ui/components/switch";
import { Tags } from "@cendekia/ui/components/tag";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { centralApi, centralKeys } from "../hooks/central-api";
import { amount } from "../model/form-plan";
import { waveName } from "../model/intake";

/** The office says which form the schools of the foundation may start from (0059 FR-008). */
export function SharedFormsCard({ unit, canChange }: { unit: string; canChange: boolean }) {
  const client = useQueryClient();
  const query = useQuery({
    queryKey: centralKeys.shared(unit),
    queryFn: () => centralApi.shared(unit),
  });
  const command = useCommand<{ form: SharedForm; shared: boolean }, SharedForm[]>({
    send: (_, { form, shared }) => centralApi.share(unit, form, shared),
    done: (forms) => {
      toast.success(m.adm_saved());
      client.setQueryData(centralKeys.shared(unit), forms);
    },
  });
  return (
    <Card>
      <CardHeader icon={false} title={m.shared_forms()} />
      <p className="px-5 pb-2 text-sm text-muted-foreground">{m.shared_forms_about()}</p>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.length === 0 ? (
            <EmptyState title={m.shared_forms_none()} description={m.shared_forms_none_hint()} />
          ) : undefined
        }
      >
        {(forms) => (
          <ul className="divide-y px-5 pb-1.5 text-sm">
            {forms.map((form) => {
              const name = waveName(form);
              return (
                <li key={form.id} className="flex min-h-16 items-center justify-between gap-4 py-3">
                  <span className="min-w-0">
                    <span className="block font-medium wrap-anywhere">{form.schoolName}</span>
                    <Tags items={[name, form.gradeLevel, form.schoolYear]} />
                    <span className="block text-muted-foreground">
                      {m.shared_forms_asks({
                        amount: amount([
                          ...(form.form?.asks ?? []),
                          ...(form.form?.questions ?? []),
                        ]),
                      })}
                    </span>
                  </span>
                  <Switch
                    aria-label={m.shared_forms_share({ wave: name, school: form.schoolName })}
                    checked={form.shared}
                    disabled={!canChange || command.busy}
                    onCheckedChange={(shared) => command.run({ form, shared })}
                  />
                </li>
              );
            })}
          </ul>
        )}
      </ListState>
      <Failure text={command.failure} />
    </Card>
  );
}
