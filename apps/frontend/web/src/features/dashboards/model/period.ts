import { m } from "@cendekia/i18n/messages";

/** The greeting for the hour of the day, in the person's local time. */
export function greetingFor(hour: number, name: string): string {
  if (hour < 11) return m.dashboard_greeting_morning({ name });
  if (hour < 15) return m.dashboard_greeting_midday({ name });
  if (hour < 18) return m.dashboard_greeting_afternoon({ name });
  return m.dashboard_greeting_evening({ name });
}

/** First name for the greeting, skipping honorifics such as "Hj." */
export const firstName = (person: string) =>
  person.split(" ").find((w) => w && !w.endsWith(".")) ?? person;
