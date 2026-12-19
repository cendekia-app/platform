import { m } from "@cendekia/i18n/messages";
import { Select } from "@cendekia/ui/components/select";

import { useScopeSelector } from "../hooks/use-class-scope";

/**
 * The class or child selector beside the lens switcher (spec 0005 UX-004). It is hidden, not disabled, when there is
 * nothing to choose; a single class or child is stated by the page itself through its scope label.
 */
export function ClassScopeSelect() {
  const scope = useScopeSelector();
  return <ScopeSelect scope={scope} />;
}

export function ScopeSelect({
  scope,
}: {
  scope: Pick<
    ReturnType<typeof useScopeSelector>,
    "kind" | "options" | "selected" | "showSelector" | "setSelected"
  >;
}) {
  if (!scope.showSelector || scope.selected === null) return null;
  const name = scope.kind === "child" ? m.shell_scope_pick_child() : m.shell_scope_pick_class();
  return (
    <Select
      aria-label={name}
      value={scope.selected}
      onValueChange={scope.setSelected}
      options={scope.options.map((o) => ({ value: o.value, label: o.label, hint: o.group }))}
      className="h-8 w-auto max-w-40 min-w-0 shrink text-sm sm:max-w-56"
    />
  );
}
