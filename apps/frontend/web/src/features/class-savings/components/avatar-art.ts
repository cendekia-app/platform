import portraits from "./class-portraits.svg";

/** The preview's DiceBear Toon Head artwork, bundled locally so no student name leaves the app.
 * Johan Melin, CC BY 4.0. Source and license are embedded in the SVG. */
export function portraitStyle(name: string) {
  const count = 24;
  let index = 0;
  for (const letter of name) index = (index * 31 + letter.charCodeAt(0)) % count;
  return {
    backgroundImage: "url(" + portraits + ")",
    backgroundSize: "auto 100%",
    backgroundPosition: (index * 100) / (count - 1) + "% center",
  };
}
