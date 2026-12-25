/** What a formula is made of, close to MathML so that a browser and a screen reader understand it. */
export type Formula =
  | { is: "row"; parts: Formula[] }
  | { is: "number" | "name" | "sign" | "words"; text: string }
  | { is: "fraction"; top: Formula; bottom: Formula }
  | { is: "root"; of: Formula; degree?: Formula }
  | { is: "raised"; base: Formula; up?: Formula; down?: Formula }
  | { is: "topped"; base: Formula; mark: string };

/** Commands that stand for one sign, by the names of LaTeX. */
const signs: Record<string, string> = {
  times: "×",
  div: "÷",
  cdot: "·",
  pm: "±",
  mp: "∓",
  le: "≤",
  leq: "≤",
  ge: "≥",
  geq: "≥",
  ne: "≠",
  neq: "≠",
  approx: "≈",
  equiv: "≡",
  sim: "∼",
  cong: "≅",
  infty: "∞",
  angle: "∠",
  triangle: "△",
  parallel: "∥",
  perp: "⊥",
  to: "→",
  rightarrow: "→",
  leftarrow: "←",
  Rightarrow: "⇒",
  Leftrightarrow: "⇔",
  rightleftharpoons: "⇌",
  in: "∈",
  notin: "∉",
  subset: "⊂",
  subseteq: "⊆",
  cup: "∪",
  cap: "∩",
  emptyset: "∅",
  forall: "∀",
  exists: "∃",
  sum: "∑",
  prod: "∏",
  int: "∫",
  circ: "∘",
  degree: "°",
  percent: "%",
  ldots: "…",
  dots: "…",
  cdots: "⋯",
  "{": "{",
  "}": "}",
  "%": "%",
};
const names: Record<string, string> = {
  alpha: "α",
  beta: "β",
  gamma: "γ",
  delta: "δ",
  epsilon: "ε",
  theta: "θ",
  lambda: "λ",
  mu: "μ",
  pi: "π",
  rho: "ρ",
  sigma: "σ",
  tau: "τ",
  phi: "φ",
  omega: "ω",
  Delta: "Δ",
  Sigma: "Σ",
  Omega: "Ω",
};
const functions = new Set(["sin", "cos", "tan", "cot", "sec", "csc", "log", "ln", "lim", "det"]);
const marks: Record<string, string> = { vec: "→", overline: "¯", bar: "¯", hat: "^" };
const silent = new Set(["left", "right", "displaystyle", ",", ";", ":", "!", " "]);

/** A formula nested deeper than this is a mistake, and a page must survive it. */
const deepest = 30;

const token = /\\([A-Za-z]+|.)|\d+(?:[.,]\d+)*|\s+|[\s\S]/gu;

/** Reads the part of LaTeX that school formulas need. What it does not know makes the whole formula undefined. */
export function readFormula(source: string): Formula | undefined {
  const found = Array.from(source.matchAll(token)).filter(([one]) => one.trim());
  const tokens = found.map(([one]) => one);
  const places = found.map(({ index }) => index);
  let at = 0;
  let depth = 0;
  const failed = () => new SyntaxError("formula");

  function group(): Formula {
    if (tokens[at] !== "{") return piece();
    at++;
    const inside = row("}");
    if (tokens[at++] !== "}") throw failed();
    return inside;
  }
  /** Words keep their spaces, which mean nothing anywhere else. */
  function words(): Formula {
    const text = /^\{([^{}]*)\}/.exec(source.slice(places[at]))?.[1];
    if (text === undefined) throw failed();
    while (tokens[at++] !== "}");
    return { is: "words", text };
  }
  function command(name: string): Formula {
    if (name === "frac" || name === "dfrac" || name === "tfrac")
      return { is: "fraction", top: group(), bottom: group() };
    if (name === "sqrt") {
      if (tokens[at] !== "[") return { is: "root", of: group() };
      at++;
      const degree = row("]");
      if (tokens[at++] !== "]") throw failed();
      return { is: "root", degree, of: group() };
    }
    if (name === "text" || name === "mathrm") return words();
    const mark = marks[name];
    if (mark) return { is: "topped", base: group(), mark };
    if (functions.has(name)) return { is: "words", text: name };
    const letter = names[name];
    if (letter) return { is: "name", text: letter };
    const sign = signs[name];
    if (sign) return { is: "sign", text: sign };
    if (silent.has(name)) return { is: "row", parts: [] };
    throw failed();
  }
  function piece(): Formula {
    const next = tokens[at++];
    if (next === undefined || next === "}" || next === "^" || next === "_") throw failed();
    if (next === "{") {
      at--;
      return group();
    }
    if (next.startsWith("\\")) return command(next.slice(1));
    if (/^\d/.test(next)) return { is: "number", text: next };
    return { is: /^\p{L}$/u.test(next) ? "name" : "sign", text: next === "-" ? "−" : next };
  }
  function row(end?: string): Formula {
    if (++depth > deepest) throw failed();
    const parts: Formula[] = [];
    while (at < tokens.length && tokens[at] !== end) {
      const base = piece();
      const more: { up?: Formula; down?: Formula } = {};
      for (let side = tokens[at]; side === "^" || side === "_"; side = tokens[at]) {
        const place = side === "^" ? "up" : "down";
        if (more[place]) throw failed();
        at++;
        more[place] = group();
      }
      parts.push(more.up || more.down ? { is: "raised", base, ...more } : base);
    }
    depth--;
    const [only] = parts;
    return parts.length === 1 && only ? only : { is: "row", parts };
  }

  try {
    const all = row();
    return tokens.length ? all : undefined;
  } catch (error) {
    if (error instanceof SyntaxError) return undefined;
    throw error;
  }
}
