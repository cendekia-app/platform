/** Indonesian particles that stay lowercase inside a title (PUEBI), unless they open it. */
const minor = new Set([
  "dan",
  "atau",
  "di",
  "ke",
  "dari",
  "yang",
  "untuk",
  "pada",
  "dengan",
  "per",
]);

/**
 * Title case for navigation labels, as in the prototype ("Setoran kelas" → "Setoran Kelas"). Words already holding a
 * capital after the first letter (SDM, e-Rapor) or written all in capitals are kept as written, minor particles stay
 * lowercase, and a prefixed word ("e-rapor") capitalises after its hyphen.
 */
export function titleCase(label: string): string {
  return label
    .split(" ")
    .map((word, i) => {
      if (
        !word ||
        /[A-Z]/.test(word.slice(1)) ||
        (/^[^a-z]/.test(word) && word === word.toUpperCase())
      )
        return word;
      if (i > 0 && minor.has(word)) return word;
      if (/^[a-z]-/.test(word))
        return word.slice(0, 2) + word.charAt(2).toUpperCase() + word.slice(3);
      return word.charAt(0).toUpperCase() + word.slice(1);
    })
    .join(" ");
}
