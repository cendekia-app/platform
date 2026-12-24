import type { Subject } from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";
import { Select } from "@cendekia/ui/components/select";

import type { QuestionList, Shelf } from "../hooks/use-question-list";
import { kindName, kinds, type Kind } from "../model/question";

const any = "any";

/** Which questions the bank shows; an exam already fixes the subject. */
export function BankFilters({
  bank: { asked, ask },
  subjects,
}: {
  bank: QuestionList;
  subjects?: readonly Subject[];
}) {
  return (
    <>
      {subjects && (
        <Select
          aria-label={m.exm_subject()}
          className="w-44"
          value={asked.subjectId ?? any}
          onValueChange={(value) => ask({ subjectId: value === any ? undefined : value })}
          options={[
            { value: any, label: m.exm_any_subject() },
            ...subjects.map(({ id, name }) => ({ value: id, label: name })),
          ]}
        />
      )}
      <Select
        aria-label={m.exm_kind()}
        className="w-48"
        value={asked.kind ?? any}
        onValueChange={(value) => ask({ kind: value === any ? undefined : (value as Kind) })}
        options={[
          { value: any, label: m.exm_any_kind() },
          ...kinds.map((value) => ({ value, label: kindName(value) })),
        ]}
      />
      <Select
        aria-label={m.exm_shelf()}
        className="w-36"
        value={asked.shelf}
        onValueChange={(value) => ask({ shelf: value as Shelf })}
        options={[
          { value: "all", label: m.exm_shelf_all() },
          { value: "mine", label: m.exm_shelf_mine() },
          { value: "archived", label: m.exm_shelf_archived() },
        ]}
      />
    </>
  );
}
