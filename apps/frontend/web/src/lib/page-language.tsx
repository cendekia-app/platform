import { speak } from "@cendekia/i18n";
import { type ReactNode, useEffect } from "react";

/** The language a school chose for a wave. Indonesian leaves the reader's own choice alone. */
type Language = "id" | "en" | undefined;

const english = (language: Language) => (language === "en" ? "en" : undefined);

/** Writes the words of one printed sheet in the language of its wave. `make` leaves no words to a component of its own. */
export function speaking<T>(language: Language, make: () => T): T {
  const before = speak(english(language));
  try {
    return make();
  } finally {
    speak(before);
  }
}

/** A whole page in the language the school chose. The language of the device stays as it is. */
export function InLanguage({ language, children }: { language: Language; children: ReactNode }) {
  // The children read their words while they render, which is before any effect.
  speak(english(language));
  useEffect(() => {
    speak(english(language));
    const { documentElement } = document;
    const before = documentElement.lang;
    if (language === "en") documentElement.lang = "en";
    return () => {
      speak(undefined);
      documentElement.lang = before;
    };
  }, [language]);
  return children;
}
