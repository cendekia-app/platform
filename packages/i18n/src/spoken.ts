import { getLocale, overwriteGetLocale } from "./paraglide/runtime.js";

let spoken: "en" | undefined;
let reader: typeof getLocale | undefined;

/**
 * Says every message and date in English until it is taken back, whatever language the reader chose for the app. For a page
 * or a sheet whose words belong to somebody else, such as the form of an international class. Returns what was spoken before.
 */
export function speak(language: "en" | undefined) {
  if (!reader) {
    const chosen = (reader = getLocale);
    overwriteGetLocale(() => spoken ?? chosen());
  }
  const before = spoken;
  spoken = language;
  return before;
}

/** The language of dates. They are Indonesian everywhere else, because the documents of a school are. */
export const dateTag = () => (spoken === "en" ? "en-GB" : "id-ID");
