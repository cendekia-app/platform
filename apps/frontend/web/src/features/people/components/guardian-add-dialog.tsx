import type { GuardianMatch, Student } from "@cendekia/api-client/people";
import { createGuardianBodyNikMax } from "@cendekia/contracts/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { findGuardians, link, register } from "../hooks/guardian-api";
import {
  checkContact,
  contact,
  identifierProblem,
  newGuardian,
  phoneNumber,
  problemCode,
  type Contact,
  type ContactProblems,
} from "../model/guardian";
import {
  complete,
  ContactFields,
  GuardianDialog,
  RelationFields,
  type Outcome,
  type RelationDraft,
} from "./guardian-form";
import { control } from "./student-status-dialog";

type Kind = "nik" | "phone";
type Search = { kind: Kind; typed: string };
type Step =
  | { name: "search" }
  | { name: "choose"; matches: GuardianMatch[] }
  | { name: "register"; known: Partial<Record<Kind, string>> };
type Props = {
  unit: string;
  student: Student;
  /** The student's current primary guardian, named when this one would replace them. */
  primary?: string;
  close: (outcome: Outcome) => void;
};

/** Search the foundation first, then link the match or register someone new. */
export function GuardianAddDialog(props: Props) {
  const [step, go] = useState<Step>({ name: "search" });
  const [search, setSearch] = useState<Search>({ kind: "nik", typed: "" });
  const again = () => go({ name: "search" });
  if (step.name === "choose") return <Choose {...props} matches={step.matches} again={again} />;
  if (step.name === "register") return <Register {...props} known={step.known} again={again} />;
  return <Find {...props} search={search} setSearch={setSearch} go={go} />;
}

function Find({
  unit,
  close,
  search,
  setSearch,
  go,
}: Props & { search: Search; setSearch: (search: Search) => void; go: (step: Step) => void }) {
  const [problem, setProblem] = useState<string>();
  const { kind, typed } = search;
  const found = useMutation({
    gcTime: 0,
    mutationFn: () =>
      findGuardians(unit, kind === "nik" ? { nik: typed.trim() } : { phone: phoneNumber(typed) }),
    onSuccess: (matches) => {
      if (matches.length) go({ name: "choose", matches });
    },
  });
  const nobody = found.data?.length === 0;
  function change(next: Search) {
    setSearch(next);
    setProblem(undefined);
    found.reset();
  }
  return (
    <GuardianDialog
      title={m.family_add()}
      note={m.family_add_note()}
      action={m.pupil_find()}
      busy={found.isPending}
      error={found.error}
      close={close}
      submit={() => {
        const wrong = identifierProblem(kind, typed);
        setProblem(wrong);
        if (!wrong) found.mutate();
      }}
    >
      <Field label={m.family_search_by()} htmlFor="search-by">
        <select
          id="search-by"
          className={control}
          value={kind}
          onChange={(e) => change({ kind: e.target.value as Kind, typed: "" })}
        >
          <option value="nik">{m.staff_nik()}</option>
          <option value="phone">{m.family_phone()}</option>
        </select>
      </Field>
      <Field label={kind === "nik" ? m.staff_nik() : m.family_phone()} error={problem}>
        <Input
          key={kind}
          required
          type={kind === "nik" ? "text" : "tel"}
          inputMode={kind === "nik" ? "numeric" : undefined}
          maxLength={kind === "nik" ? createGuardianBodyNikMax : 24}
          value={typed}
          onChange={(e) => change({ kind, typed: e.target.value })}
        />
      </Field>
      <output>{nobody && m.family_not_found()}</output>
      <Button
        className="justify-self-start"
        onClick={() => go({ name: "register", known: nobody ? { [kind]: typed } : {} })}
      >
        {nobody ? m.family_register() : m.family_without_number()}
      </Button>
    </GuardianDialog>
  );
}

const draft = (primary?: string): RelationDraft => ({ relationship: "", isPrimary: !primary });
const replacing = (primary?: string) => primary && m.family_replaces({ name: primary });

function Choose({
  unit,
  student,
  primary,
  close,
  matches,
  again,
}: Props & { matches: GuardianMatch[]; again: () => void }) {
  const [token, pick] = useState(matches.length === 1 ? matches[0]?.matchToken : undefined);
  const [relation, setRelation] = useState(() => draft(primary));
  const [key, setKey] = useState(() => crypto.randomUUID());
  const save = useMutation({
    gcTime: 0,
    mutationFn: async () => {
      if (token && complete(relation))
        await link(unit, student.id, { ...relation, matchToken: token }, key);
    },
    onSuccess: () => close("saved"),
  });
  function changed() {
    setKey(crypto.randomUUID());
    save.reset();
  }
  return (
    <GuardianDialog
      title={m.family_add()}
      note={m.family_found_note()}
      action={m.family_link()}
      disabled={!token || !complete(relation)}
      busy={save.isPending}
      error={save.error}
      close={close}
      submit={() => save.mutate()}
    >
      <Field label={m.family_found()}>
        <ChoiceGroup
          value={token ?? ""}
          onValueChange={(value) => {
            pick(value);
            changed();
          }}
        >
          {matches.map((row) => (
            <ChoiceItem key={row.matchToken} value={row.matchToken}>
              {row.maskedName}
              {row.linkedInThisUnit && (
                <span className="block text-muted-foreground">{m.family_known_here()}</span>
              )}
            </ChoiceItem>
          ))}
        </ChoiceGroup>
      </Field>
      <SearchAgain again={again} />
      <RelationFields
        value={relation}
        replaces={replacing(primary)}
        change={(value) => {
          setRelation(value);
          changed();
        }}
      />
    </GuardianDialog>
  );
}

function Register({
  unit,
  student,
  primary,
  close,
  known,
  again,
}: Props & { known: Partial<Record<Kind, string>>; again: () => void }) {
  const [person, setPerson] = useState<Contact>(() => contact(undefined, known));
  const [relation, setRelation] = useState(() => draft(primary));
  const [problems, setProblems] = useState<ContactProblems>({});
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [duplicate, setDuplicate] = useState(false);
  const [ack, setAck] = useState(false);
  const save = useMutation({
    gcTime: 0,
    mutationFn: async () => {
      if (complete(relation))
        await register(unit, newGuardian(person, { ...relation, studentId: student.id }, ack), key);
    },
    onSuccess: () => close("saved"),
    onError: (error) => {
      if (problemCode(error) === "possible-duplicate-guardian") setDuplicate(true);
    },
  });
  function changed() {
    setKey(crypto.randomUUID());
    save.reset();
  }
  return (
    <GuardianDialog
      title={m.family_register()}
      action={m.period_save()}
      disabled={!complete(relation) || (duplicate && !ack)}
      busy={save.isPending}
      error={save.error}
      close={close}
      submit={() => {
        const wrong = checkContact(person);
        setProblems(wrong);
        if (!Object.keys(wrong).length) save.mutate();
      }}
    >
      <SearchAgain again={again} />
      <ContactFields
        value={person}
        problems={problems}
        change={(value) => {
          if (value.phone !== person.phone) {
            setDuplicate(false);
            setAck(false);
          }
          setPerson(value);
          setProblems({});
          changed();
        }}
      />
      <RelationFields
        value={relation}
        replaces={replacing(primary)}
        change={(value) => {
          setRelation(value);
          changed();
        }}
      />
      {duplicate && (
        <label className="flex items-start gap-2">
          <Checkbox
            checked={ack}
            onCheckedChange={(checked) => {
              setAck(checked === true);
              setKey(crypto.randomUUID());
            }}
          />
          {m.family_ack()}
        </label>
      )}
    </GuardianDialog>
  );
}

function SearchAgain({ again }: { again: () => void }) {
  return (
    <Button className="justify-self-start" onClick={again}>
      {m.family_search_again()}
    </Button>
  );
}
