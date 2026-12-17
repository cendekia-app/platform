export type PortraitSpec = {
  bg: string;
  skin: string;
  skinShadow: string;
  hair: string;
  shirt: string;
  hairStyle: 0 | 1 | 2 | 3;
  hasGlasses: boolean;
  smile: "warm" | "open";
};

const BACKGROUNDS = ["#dbe5fd", "#e3eafd", "#eaf0fe"] as const;
const SKINS = [
  ["#f3cfa8", "#e2b68a"],
  ["#e8bc92", "#d4a274"],
  ["#d7a173", "#c0895c"],
  ["#c58c61", "#ac744b"],
  ["#f6d9b8", "#e5c29c"],
] as const;
const HAIRS = ["#1f2430", "#2f2723", "#3e2f24", "#18223f"] as const;
const SHIRTS = ["#2453e6", "#1d44bf", "#17255c", "#13a39e", "#4b5563", "#3b65d9"] as const;

function hashSeed(seed: string): number {
  let hash = 2166136261;
  for (let i = 0; i < seed.length; i++) {
    hash ^= seed.charCodeAt(i);
    hash = Math.imul(hash, 16777619);
  }
  return hash >>> 0;
}

/** Deterministic illustrated portrait specification derived from a person's name. */
export function portraitSpec(seed: string): PortraitSpec {
  const h = hashSeed(seed.trim().toLocaleLowerCase("id-ID") || "cendekia");
  const bg = BACKGROUNDS[h % BACKGROUNDS.length] ?? BACKGROUNDS[0];
  const [skin, skinShadow] = SKINS[(h >>> 3) % SKINS.length] ?? SKINS[0];
  const hair = HAIRS[(h >>> 7) % HAIRS.length] ?? HAIRS[0];
  const shirt = SHIRTS[(h >>> 11) % SHIRTS.length] ?? SHIRTS[0];
  const hairStyle = ((h >>> 15) % 4) as 0 | 1 | 2 | 3;
  const hasGlasses = ((h >>> 18) & 7) === 0;
  const smile = ((h >>> 21) & 1) === 0 ? "warm" : "open";
  return { bg, skin, skinShadow, hair, shirt, hairStyle, hasGlasses, smile };
}

function hairPaths(style: PortraitSpec["hairStyle"], color: string): string {
  if (style === 1) {
    return `<path d="M16 32c0-11 7-18 16-18s16 7 16 18v12c-3-4-7-5-16-5s-13 1-16 5V32z" fill="${color}"/>`;
  }
  if (style === 2) {
    return `<path d="M18 30c0-10 6-16 14-16s14 6 14 16c-3-5-8-7-14-7s-11 2-14 7z" fill="${color}"/><circle cx="32" cy="14" r="5" fill="${color}"/>`;
  }
  if (style === 3) {
    return `<path d="M17 31c1-11 7-17 15-17s14 6 15 17c-4-4-8-6-15-6s-11 2-15 6z" fill="${color}"/>`;
  }
  return `<path d="M18 29c1-9 7-15 14-15s13 6 14 15c-4-5-9-6-14-6s-10 1-14 6z" fill="${color}"/>`;
}

/** Draws one illustrated portrait as an SVG data URI, zero external requests. */
export function drawPortrait(seed: string): string {
  const s = portraitSpec(seed);
  const mouth =
    s.smile === "open"
      ? `<path d="M27.5 39.5c1.3 2.3 7.7 2.3 9 0" fill="none" stroke="#3b2620" stroke-width="1.8" stroke-linecap="round"/>`
      : `<path d="M28 39.5c1.5 1.8 6.5 1.8 8 0" fill="none" stroke="#3b2620" stroke-width="1.7" stroke-linecap="round"/>`;
  const glasses = s.hasGlasses
    ? `<g fill="none" stroke="#1f2430" stroke-width="1.5"><circle cx="26.5" cy="33" r="3.6"/><circle cx="37.5" cy="33" r="3.6"/><path d="M30.1 33h3.8"/></g>`
    : "";
  const svg = [
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">`,
    `<rect width="64" height="64" rx="32" fill="${s.bg}"/>`,
    `<path d="M12 64c2-11 10-16 20-16s18 5 20 16z" fill="${s.shirt}"/>`,
    `<path d="M27 46h10v6c0 2.5-2.2 4-5 4s-5-1.5-5-4v-6z" fill="${s.skinShadow}"/>`,
    `<ellipse cx="32" cy="33" rx="13" ry="14.5" fill="${s.skin}"/>`,
    hairPaths(s.hairStyle, s.hair),
    `<circle cx="26.5" cy="33" r="1.7" fill="#18181b"/>`,
    `<circle cx="37.5" cy="33" r="1.7" fill="#18181b"/>`,
    glasses,
    mouth,
    `</svg>`,
  ].join("");
  return `data:image/svg+xml;utf8,${encodeURIComponent(svg)}`;
}
