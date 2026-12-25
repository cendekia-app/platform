import type { Grant, GrantList } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { HandCoinsIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { grantApi, keys } from "../hooks/quality-api";
import { grantName, openingGrant } from "../model/grant";
import { GrantDialog } from "./grant-dialog";

export type OneGrant = {
  unit: string;
  grant: Grant;
  /** Switches to another grant. */
  picker: ReactNode;
  /** Opens the form for another grant; undefined for who may not plan. */
  onAdd?: () => void;
  /** Shows what a change left, and says so. */
  settle: (saved: Grant, message: string) => void;
};

type Shared = { title: string; canPlan: boolean; children: (one: OneGrant) => ReactNode };

/** The plan and the cash book show one grant of the school; without any, both offer to add the first. */
export function WithGrant({ unit, ...page }: Shared & { unit: string | null }) {
  if (!unit) return <PickUnit title={page.title} />;
  return <Gate key={unit} unit={unit} {...page} />;
}

function Gate({ unit, title, canPlan, children }: Shared & { unit: string }) {
  const client = useQueryClient();
  const [wanted, go] = useQueryState("dana", parseAsString);
  const [adding, add] = useState(false);
  const list = useQuery({ queryKey: keys.grants(unit), queryFn: () => grantApi.list(unit) });
  const chosen = list.data && openingGrant(list.data.items, wanted, list.data.today);
  const one = useQuery({
    queryKey: keys.grant(unit, chosen?.id ?? ""),
    queryFn: () => grantApi.one(unit, chosen?.id ?? ""),
    enabled: !!chosen,
  });
  const settle = (saved: Grant, message: string) => {
    client.setQueryData(keys.grant(unit, saved.id), saved);
    void client.invalidateQueries({ queryKey: keys.grants(unit) });
    toast.success(message);
  };
  const dialog = adding && list.data && (
    <GrantDialog
      {...{ unit }}
      list={list.data}
      onSaved={(saved) => {
        settle(saved, m.bos_saved());
        void go(saved.id);
        add(false);
      }}
      onClose={() => add(false)}
    />
  );
  if (chosen && one.data)
    return (
      <>
        {children({
          unit,
          grant: one.data,
          picker: <Picker list={list.data} value={chosen.id} onPick={(id) => void go(id)} />,
          onAdd: canPlan ? () => add(true) : undefined,
          settle,
        })}
        {dialog}
      </>
    );
  return (
    <Page>
      <PageHeader title={title} />
      <Block>
        <Card>
          <ListState<Grant | GrantList>
            query={chosen ? one : list}
            explain={errorMessage}
            empty={
              list.data &&
              !chosen && (
                <EmptyState
                  icon={<HandCoinsIcon aria-hidden />}
                  title={m.bos_none()}
                  description={canPlan ? m.bos_none_hint() : m.bos_none_wait()}
                  action={
                    canPlan && (
                      <Button variant="primary" onClick={() => add(true)}>
                        {m.bos_add()}
                      </Button>
                    )
                  }
                />
              )
            }
          >
            {() => null}
          </ListState>
        </Card>
      </Block>
      {dialog}
    </Page>
  );
}

function Picker({
  list,
  value,
  onPick,
}: {
  list: GrantList | undefined;
  value: string;
  onPick: (id: string) => void;
}) {
  return (
    <Select
      aria-label={m.bos_grant()}
      className="@3xl:w-56"
      value={value}
      onValueChange={onPick}
      options={(list?.items ?? []).map((one) => ({ value: one.id, label: grantName(one) }))}
    />
  );
}
