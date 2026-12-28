import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useState } from "react";

type Control = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement;

function explain(control: Control): string {
  const { validity } = control;
  if (validity.valueMissing) return m.form_required();
  if (control instanceof HTMLInputElement && control.type === "date") {
    if (validity.rangeUnderflow)
      return m.form_date_from({ date: formatDate(new Date(control.min)) });
    if (validity.rangeOverflow)
      return m.form_date_until({ date: formatDate(new Date(control.max)) });
  }
  return control.title || m.form_invalid();
}

/** The control a person can reach: a Select or radio group keeps its value in a hidden twin beside it. */
function reachable(control: Control): HTMLElement | null {
  if (control.getAttribute("aria-hidden") !== "true") return control;
  return control.closest('[data-slot="field"]')?.querySelector<HTMLElement>("button") ?? null;
}

/**
 * Checks a form's own rules (required, pattern, range) and says what is wrong under each field in the app's words,
 * instead of the browser's bubble. Put `noValidate` on the form, call `check` first on submit, and give each Field
 * `errors[name]`. A fieldset checks one step of a longer form.
 */
export function useFormCheck() {
  const [errors, setErrors] = useState<Readonly<Record<string, string>>>({});
  return {
    errors,
    clear: () => setErrors({}),
    /** True when the form may be sent; otherwise focus moves to the first field to fix. */
    check: (form: HTMLFormElement | HTMLFieldSetElement): boolean => {
      const wrong = (Array.from(form.elements) as Control[]).filter(
        (control) => control.name && control.willValidate && !control.validity.valid,
      );
      setErrors(
        Object.fromEntries(wrong.toReversed().map((control) => [control.name, explain(control)])),
      );
      const [first] = wrong;
      if (first) reachable(first)?.focus();
      return !first;
    },
  };
}
