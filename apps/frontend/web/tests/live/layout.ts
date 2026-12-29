import { expect, type Page, test } from "@playwright/test";

/** One visible defect: what is wrong, the words it concerns and where they stand. */
type Defect = { kind: "edge" | "cut" | "overlap" | "outside"; text: string; at: string };
type Word = { el: Element; box: Element | null; rect: DOMRect; text: string };
type Add = (kind: Defect["kind"], text: string, el: Element, box: Element | null) => void;

/** Takes the defects of one look at the page that were not reported before. `picture` writes what the page looks like to a file. */
type Report = (
  defects: Defect[],
  route: string,
  picture: (path: string) => Promise<boolean>,
) => Promise<void>;

/**
 * Looks at the page each time it settles after a change, so every state a journey passes through is covered: words
 * against the edge of a card or dialog, words cut without an ellipsis, sentences cut at all, words over words, and controls outside their box.
 */
export async function watchLayout(page: Page, report: Report) {
  const seen = new Set<string>();
  await page.exposeBinding("reportLayout", async ({ frame }, defects: Defect[]) => {
    const route = new URL(frame.url()).pathname.replaceAll(/[0-9a-f-]{36}/g, ":id");
    const fresh = defects.filter(({ kind, at }) => !seen.has(`${route} ${kind} ${at}`));
    if (fresh.length === 0) return;
    fresh.forEach(({ kind, at }) => seen.add(`${route} ${kind} ${at}`));
    await report(fresh, route, (path) =>
      page.screenshot({ path, animations: "disabled" }).then(
        () => true,
        () => false,
      ),
    );
  });
  await page.addInitScript(inspect);
}

/** Fails the running test for each defect, at its end, and keeps the picture with its results. */
export function failOnDefects(who: string): Report {
  const results = test.info();
  let count = 0;
  return async (defects, route, picture) => {
    // First the failure, then the picture: a page that closes meanwhile loses only the picture.
    expect.soft(defects, `${who} ${route} looks broken`).toEqual([]);
    const path = results.outputPath(
      `${who} ${route}`.replaceAll(/[^\w-]+/g, "-") + `-${++count}.png`,
    );
    if (await picture(path)) await results.attach(`${who} ${route}`, { path });
  };
}

/** Runs in the page, so everything it uses has to live inside it. */
/* oxlint-disable unicorn/consistent-function-scoping */
function inspect() {
  const boxes = '[data-slot="card"], [role="dialog"], [role="alertdialog"]';
  const name = (el: Element) =>
    `${el.tagName.toLowerCase()}.${(el.getAttribute("class") ?? "").split(/\s+/).slice(0, 6).join(".")}`;
  /** The box and its place on the page, so the same defect in two cards is two reports and in fifty rows is one. */
  const place = (box: Element | null) =>
    box ? `${name(box)} ${[...document.querySelectorAll(boxes)].indexOf(box) + 1}` : "page";
  const shown = (el: Element) =>
    el.checkVisibility({ opacityProperty: true, visibilityProperty: true }) &&
    !el.closest('[aria-hidden="true"], [inert], .sr-only');
  /** Whether something between the element and its box moves or clips it on purpose. */
  const apart = (el: Element, box: Element | null) => {
    for (let at: Element | null = el; at && at !== box; at = at.parentElement) {
      const style = getComputedStyle(at);
      if (/auto|scroll/.test(style.overflowX)) return true;
      if (/absolute|fixed|sticky/.test(style.position)) return true;
      if (style.clipPath !== "none" || style.transform !== "none") return true;
    }
    return false;
  };

  /** An ellipsis may shorten a name or a label, never a sentence. */
  const cut = (el: Element, text: string) => {
    const style = getComputedStyle(el);
    if (!/hidden|clip/.test(style.overflowX) || style.webkitLineClamp !== "none") return false;
    if (el.clientWidth <= 2 || el.scrollWidth <= el.clientWidth + 2) return false;
    return style.textOverflow !== "ellipsis" || /[.!?](\s|$)/.test(text);
  };

  /** Where a text shortened to a number of lines ends. The lines after it still have a place, but nobody sees them. */
  const lastLine = (el: Element, box: Element | null) => {
    for (let at: Element | null = el; at && at !== box; at = at.parentElement)
      if (getComputedStyle(at).webkitLineClamp !== "none") return at.getBoundingClientRect().bottom;
    return Infinity;
  };

  /** The lines of text on the page that are neither cut nor clipped on purpose. */
  const read = (add: Add) => {
    const words: Word[] = [];
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    for (let node = walker.nextNode(); node; node = walker.nextNode()) {
      const el = node.parentElement;
      const text = (node.textContent ?? "").trim();
      if (!el || !text || /^(SCRIPT|STYLE|OPTION|TITLE)$/.test(el.tagName) || !shown(el)) continue;
      const box = el.closest(boxes);
      if (cut(el, text)) add("cut", text, el, box);
      if (getComputedStyle(el).textOverflow === "ellipsis" || apart(el, box)) continue;
      const range = document.createRange();
      range.selectNodeContents(node);
      const end = lastLine(el, box);
      for (const rect of range.getClientRects())
        if (rect.width > 2 && rect.height > 2 && rect.top < end - 2)
          words.push({ el, box, rect, text });
    }
    return words;
  };
  const atEdge = ({ box, rect }: Word) => {
    const edge = box?.getBoundingClientRect();
    return !!edge && (rect.left - edge.left < 7 || edge.right - rect.right < 5);
  };
  const collide = (a: Word, b: Word) => {
    if (a.box !== b.box || a.el.contains(b.el) || b.el.contains(a.el)) return false;
    const x = Math.min(a.rect.right, b.rect.right) - Math.max(a.rect.left, b.rect.left);
    const y = Math.min(a.rect.bottom, b.rect.bottom) - Math.max(a.rect.top, b.rect.top);
    return x > 3 && y > 0.4 * Math.min(a.rect.height, b.rect.height);
  };
  const leaves = (el: Element, box: Element) => {
    const [rect, edge] = [el.getBoundingClientRect(), box.getBoundingClientRect()];
    return rect.width > 4 && (rect.right > edge.right + 2 || rect.left < edge.left - 2);
  };

  const look = () => {
    const defects: Defect[] = [];
    const add: Add = (kind, text, el, box) =>
      defects.push({
        kind,
        text: text.slice(0, 60),
        at: `${name(el)} in ${place(box)}`,
      });
    const words = read(add);
    words.forEach((word, i) => {
      if (atEdge(word)) add("edge", word.text, word.el, word.box);
      for (const next of words.slice(i + 1, i + 40))
        if (collide(word, next)) add("overlap", `${word.text} / ${next.text}`, next.el, next.box);
    });
    for (const el of document.querySelectorAll("button, input, select, textarea, a[href]")) {
      const box = el.closest(boxes) ?? el.closest("main");
      if (box && shown(el) && !apart(el, box) && leaves(el, box))
        add("outside", (el.textContent || el.getAttribute("aria-label") || "").trim(), el, box);
    }
    if (defects.length > 0)
      void (window as unknown as { reportLayout: (d: Defect[]) => Promise<void> }).reportLayout(
        defects,
      );
  };

  let timer = 0;
  const settle = () => {
    clearTimeout(timer);
    timer = window.setTimeout(() => {
      const moving = document
        .getAnimations()
        .some((a) => a.playState === "running" && a.effect?.getTiming().iterations !== Infinity);
      if (moving) settle();
      else look();
    }, 250);
  };
  document.addEventListener("DOMContentLoaded", () => {
    new MutationObserver(settle).observe(document.body, {
      subtree: true,
      childList: true,
      characterData: true,
      attributes: true,
      attributeFilter: ["class", "style", "hidden"],
    });
    settle();
  });
}
