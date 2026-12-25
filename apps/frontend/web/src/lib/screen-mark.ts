/**
 * A mark in the background of an exam that nobody sees: squares that differ by one step out of 255, the least a screen
 * can show. Half of them are the same on every screen, so a screenshot can be lined up; the other half belong to one
 * student. It survives a screenshot, cropping, scaling and mostly the compression of a chat. It does not survive a photo
 * of a screen.
 */
const across = 32;
const square = 16;
const cells = across * across;
/** The size of the pattern in CSS pixels; it repeats over the whole screen. */
export const markSize = across * square;
const shared = 0x43_45_4e_44;

/** Mulberry32: small, and the same in every browser. */
function signs(seed: number) {
  let state = Math.imul(seed ^ 0x9e_37_79_b9, 0x85_eb_ca_6b);
  return Int8Array.from({ length: cells }, () => {
    state = (state + 0x6d_2b_79_f5) | 0;
    let x = Math.imul(state ^ (state >>> 15), 1 | state);
    x = (x + Math.imul(x ^ (x >>> 7), 61 | x)) ^ x;
    return (x ^ (x >>> 14)) & 1 ? 1 : -1;
  });
}

/** Squares of the shared half; the others tell the student. */
const isShared = (cell: number) => (cell + Math.floor(cell / across)) % 2 === 0;
const sharedSigns = signs(shared);

function markCells(trace: number) {
  const own = signs(trace);
  return own.map((sign, cell) => (isShared(cell) ? (sharedSigns[cell] ?? 0) : sign));
}

/**
 * One step out of 255. Two would survive every chat, but show as faint squares on an empty page. With one, a dark screen
 * that a chat compressed hard may not be recognised; it is then nobody's, never somebody else's.
 */
const strength = 1;

/** The pattern as pixels of 32 by 32 squares, black or white and nearly transparent, for light and dark screens alike. */
export function markPixels(trace: number) {
  const pixels = new Uint8ClampedArray(cells * 4);
  for (const [cell, sign] of markCells(trace).entries())
    pixels.set(sign > 0 ? [0, 0, 0, strength] : [255, 255, 255, strength], cell * 4);
  return { side: across, pixels };
}

/** Pixels as a canvas gives them: red, green, blue and alpha. */
export type Picture = { width: number; height: number; data: ArrayLike<number> };

/** How many small blocks stand for one square of the pattern, in each direction. */
const fine = 2;
const folded = across * fine;

type Blocks = { size: number; wide: number; high: number; values: Float32Array };

/** The background of each block, compared with the blocks around it. Text and pictures fall out. */
function backgrounds({ width, height, data }: Picture, size: number): Blocks {
  const wide = Math.floor(width / size);
  const high = Math.floor(height / size);
  const tone = new Float32Array(wide * high);
  const counts = new Uint16Array(256);
  for (let y = 0; y < high; y++)
    for (let x = 0; x < wide; x++) {
      counts.fill(0);
      let sum = 0;
      let most = 0;
      for (let j = 0; j < size; j++)
        for (let i = 0; i < size; i++) {
          const at = ((y * size + j) * width + x * size + i) * 4;
          const light = Math.round(
            (Number(data[at]) + 2 * Number(data[at + 1]) + Number(data[at + 2])) / 4,
          );
          const times = (counts[light] = (counts[light] ?? 0) + 1);
          if (times > (counts[most] ?? 0)) most = light;
        }
      let seen = 0;
      for (let light = Math.max(0, most - 3); light <= Math.min(255, most + 3); light++) {
        sum += light * (counts[light] ?? 0);
        seen += counts[light] ?? 0;
      }
      tone[y * wide + x] = seen > (size * size) / 3 ? sum / seen : Number.NaN;
    }
  const values = new Float32Array(wide * high);
  const near: number[] = [];
  for (let y = 0; y < high; y++)
    for (let x = 0; x < wide; x++) {
      const own = tone[y * wide + x] ?? Number.NaN;
      near.length = 0;
      for (let j = Math.max(0, y - 4); j <= Math.min(high - 1, y + 4); j++)
        for (let i = Math.max(0, x - 4); i <= Math.min(wide - 1, x + 4); i++) {
          const other = tone[j * wide + i] ?? Number.NaN;
          if (Math.abs(other - own) < 5) near.push(other);
        }
      if (near.length < 20) continue;
      const middle = near.reduce((a, b) => a + b) / near.length;
      // Positive where the mark makes the screen darker.
      values[y * wide + x] = middle - own;
    }
  return { size, wide, high, values };
}

/** Lays every repetition of the pattern on top of the others, for a screenshot of this many pixels per CSS pixel. */
function fold({ size, wide, high, values }: Blocks, scale: number) {
  const sums = new Float32Array(folded * folded);
  const step = (size * folded) / (markSize * scale);
  const column = Int32Array.from({ length: wide }, (_, x) => Math.floor((x + 0.5) * step) % folded);
  for (let y = 0; y < high; y++) {
    const row = (Math.floor((y + 0.5) * step) % folded) * folded;
    for (let x = 0; x < wide; x++) {
      const at = row + (column[x] ?? 0);
      sums[at] = (sums[at] ?? 0) + (values[y * wide + x] ?? 0);
    }
  }
  // Each place now holds the whole square that starts there.
  return sums.map((_, at) => {
    const x = at % folded;
    const y = at - x;
    const right = (x + 1) % folded;
    const below = (y + folded) % sums.length;
    return [y + x, y + right, below + x, below + right].reduce((all, i) => all + (sums[i] ?? 0), 0);
  });
}

/** How well the pattern fits at one place, in standard deviations of what chance gives. */
function fit(
  sums: Float32Array,
  signs: Int8Array,
  places: readonly number[],
  x: number,
  y: number,
) {
  let total = 0;
  let energy = 0;
  for (const cell of places) {
    const row = ((Math.floor(cell / across) * fine + y) % folded) * folded;
    const value = sums[row + (((cell % across) * fine + x) % folded)] ?? 0;
    total += value * (signs[cell] ?? 0);
    energy += value * value;
  }
  return energy ? total / Math.sqrt(energy) : 0;
}

const everyCell = Array.from({ length: cells }, (_, cell) => cell);
const sharedCells = everyCell.filter(isShared);
const ownCells = everyCell.filter((cell) => !isShared(cell));

/** Chance alone reaches this about once in a million tries, over all places and sizes together. */
const linedUp = 7;
/** No need to look any further. */
const certain = 12;
/** One of 40 classmates gets this by chance less than once in a thousand screenshots. */
const recognised = 4.5;

export type Found =
  | { how: "student"; trace: number }
  /** It is a screen of an exam, but of none of these students. */
  | { how: "other" }
  | { how: "nothing" };

/**
 * Says whose screen a screenshot shows. It looks at every size from 40% to 350%, in steps small enough for the width of
 * the picture, and pauses in between so that the page stays alive.
 */
export async function findMark(picture: Picture, traces: readonly number[]): Promise<Found> {
  let best = { score: 0, scale: 1, x: 0, y: 0, size: 8 };
  const longest = Math.max(picture.width, picture.height);
  const step = 1 + Math.min(0.02, (square / fine / longest) * 0.8);
  let blocks = backgrounds(picture, 4);
  for (let scale = 0.4; scale < 3.5 && best.score < certain; scale *= step) {
    const size = Math.max(3, Math.round((square * scale) / fine / 1.3));
    if (size !== blocks.size) {
      // oxlint-disable-next-line no-await-in-loop -- one size at a time keeps the page alive
      await new Promise((resolve) => setTimeout(resolve));
      blocks = backgrounds(picture, size);
    }
    const sums = fold(blocks, scale);
    for (let y = 0; y < folded; y++)
      for (let x = 0; x < folded; x++) {
        const score = fit(sums, sharedSigns, sharedCells, x, y);
        if (score > best.score) best = { score, scale, x, y, size };
      }
  }
  if (best.score < linedUp) return { how: "nothing" };
  const sums = fold(backgrounds(picture, best.size), best.scale);
  const scores = traces
    .map((trace) => ({ trace, score: fit(sums, signs(trace), ownCells, best.x, best.y) }))
    .toSorted((a, b) => b.score - a.score);
  const [first] = scores;
  return first && first.score > recognised
    ? { how: "student", trace: first.trace }
    : { how: "other" };
}
