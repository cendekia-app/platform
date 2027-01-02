import { m } from "@cendekia/i18n/messages";
import { Select } from "@cendekia/ui/components/select";

import { useScopeSelector } from "../hooks/use-class-scope";

/**
 * The class or child selector beside the lens switcher (spec 0005 UX-004). It is hidden, not disabled, when there is
 * nothing to choose; a single class or child is stated by the page itself through its scope label.
 */
export function ClassScopeSelect() {
  const scope = useScopeSelector();
  return (
    <span className="contents max-sm:hidden">
      <ScopeSelect scope={scope} />
    </span>
  );
}

/** On a phone the top bar has no room for a readable choice, so it takes its own row above the page. */
export function PhoneClassScope({ inline = false }: { inline?: boolean }) {
  const scope = useScopeSelector();
  if (!scope.showSelector || scope.selected === null) return null;
  return (
    <div className={inline ? "min-w-0 flex-1 basis-32 sm:hidden" : "px-4 pt-3 sm:hidden"}>
      <ScopeSelect scope={scope} className="w-full" />
    </div>
  );
}

export function ScopeSelect({
  scope,
  className = "h-8 w-auto max-w-40 min-w-0 shrink sm:max-w-56",
}: {
  className?: string;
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
      className={className}
    />
  );
}
