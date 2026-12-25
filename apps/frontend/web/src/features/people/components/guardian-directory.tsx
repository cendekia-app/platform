import type { GuardianSummary } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { allPages } from "~/api/all-pages";

import { guardians } from "../hooks/guardian-api";
import { GuardianDialog, type Outcome } from "./guardian-form";

/** Names are scoped to the current school. Foundation searches still require an exact identifier. */
export function GuardianDirectory({
  unit,
  close,
  back,
  choose,
}: {
  unit: string;
  close: (outcome: Outcome) => void;
  back: () => void;
  choose: (rows: GuardianSummary[]) => void;
}) {
  const [name, setName] = useState("");
  const search = useMutation({
    gcTime: 0,
    mutationFn: () => allPages((cursor) => guardians(unit, name.trim(), cursor)),
    onSuccess: (items) => {
      if (items.length) choose(items);
    },
  });
  return (
    <GuardianDialog
      title={m.family_local()}
      action={m.pupil_find()}
      disabled={name.trim().length < 2}
      busy={search.isPending}
      error={search.error}
      close={close}
      submit={() => search.mutate()}
    >
      <Field label={m.family_search()}>
        <Input
          type="search"
          minLength={2}
          required
          maxLength={100}
          value={name}
          onChange={(event) => {
            setName(event.target.value);
            search.reset();
          }}
        />
      </Field>
      {search.data?.length === 0 && <output>{m.family_no_results()}</output>}
      <Button className="justify-self-start pointer-coarse:min-h-11" onClick={back}>
        {m.family_search_by_number()}
      </Button>
    </GuardianDialog>
  );
}
