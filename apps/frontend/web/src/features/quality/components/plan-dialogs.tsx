import type { Grant, GrantItem } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";

import { AskDialog } from "~/components/forms/ask-dialog";

import { grantApi } from "../hooks/quality-api";
import { planWithout } from "../model/grant";
import { ApproveDialog } from "./approve-dialog";
import { GrantDialog } from "./grant-dialog";
import { ItemDialog } from "./item-dialog";

/** What a person is changing in the plan. An item without `item` is a new one. */
export type PlanStep =
  | { kind: "money" | "approve" | "reopen" }
  | { kind: "item"; item?: GrantItem }
  | { kind: "remove"; item: GrantItem };

export function PlanDialogs({
  unit,
  grant,
  asking,
  onSaved,
  onClose,
}: {
  unit: string;
  grant: Grant;
  asking: PlanStep;
  onSaved: (saved: Grant, message: string) => void;
  onClose: () => void;
}) {
  const shared = { unit, grant, onClose };
  const says = (message: string) => (saved: Grant) => onSaved(saved, message);
  switch (asking.kind) {
    case "money":
      return <GrantDialog {...shared} one={grant} onSaved={says(m.bos_saved())} />;
    case "item":
      return <ItemDialog {...shared} one={asking.item} onSaved={says(m.bos_item_saved())} />;
    case "remove":
      return (
        <AskDialog
          title={m.bos_item_remove_ask({ name: asking.item.name })}
          about={m.bos_item_remove_about()}
          action={m.bos_item_remove_action()}
          send={() => grantApi.plan(unit, grant, planWithout(grant.items, asking.item.id ?? ""))}
          onDone={says(m.bos_item_removed())}
          onClose={onClose}
        />
      );
    case "approve":
      return <ApproveDialog {...shared} onDone={says(m.bos_approved_done())} />;
    default:
      return (
        <AskDialog
          title={m.bos_reopen_ask()}
          about={m.bos_reopen_about()}
          action={m.bos_reopen()}
          send={() => grantApi.reopen(unit, grant)}
          onDone={says(m.bos_reopened())}
          onClose={onClose}
        />
      );
  }
}
