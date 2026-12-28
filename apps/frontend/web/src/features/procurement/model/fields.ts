import { formText } from "~/lib/form-text";

export function rupiah(form: FormData, name: string) {
  return Number(formText(form, name).replaceAll(".", ""));
}
export function dateValue(form: FormData, name: string) {
  return formText(form, name).split("/").toReversed().join("-");
}
