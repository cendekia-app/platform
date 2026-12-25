import { m } from "@cendekia/i18n/messages";

import { PersonPicker, type Found } from "~/components/directory/person-picker";

import { findPeople } from "../hooks/privacy-api";
import type { SubjectKind } from "../model/requests";

/** Finds the person a request or an answer is about. */
export function SubjectPicker({
  unit,
  kind,
  ...props
}: {
  unit: string;
  kind: SubjectKind;
  label: string;
  picked?: Found;
  onPick: (person: Found | undefined) => void;
  error?: string;
}) {
  return (
    <PersonPicker
      source={["privacy", unit, kind]}
      find={(term) => findPeople(unit, kind, term)}
      placeholder={kind === "student" ? m.privacy_search_student() : m.privacy_search_name()}
      {...props}
    />
  );
}
