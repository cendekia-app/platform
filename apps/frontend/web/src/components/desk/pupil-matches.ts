/** Match a name or class as typed by the clerk. */
export function pupilMatches<
  T extends { name: string; className: string | null; closed?: boolean },
>(pupils: readonly T[], text: string) {
  const query = text.trim().toLowerCase();
  const searching = query.length >= 2;
  const matches = !searching
    ? []
    : pupils.filter((one) => `${one.name} ${one.className ?? ""}`.toLowerCase().includes(query));
  // A closed namesake still makes a name ambiguous. Never accept a pupil hidden below the visible matches.
  return {
    searching,
    matches,
    single: matches.length === 1 && !matches[0]?.closed ? matches[0] : undefined,
  };
}
