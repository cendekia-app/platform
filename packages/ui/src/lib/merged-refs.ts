import { type Ref, type RefCallback, useMemo } from "react";

/** Hands `node` to one ref and returns how to take it back: the callback's own cleanup, or the React 18 null call. */
function attach<T>(ref: Ref<T> | undefined, node: T): () => void {
  if (typeof ref === "function") {
    const cleanup = ref(node);
    return typeof cleanup === "function" ? cleanup : () => ref(null);
  }
  if (!ref) return () => {};
  ref.current = node;
  return () => {
    ref.current = null;
  };
}

/**
 * One callback ref that hands its node to every ref given, object or callback. On detach it runs the cleanup each
 * callback returned (React 19), calls one that returned none with null, and clears object refs.
 */
export function mergeRefs<T>(...refs: (Ref<T> | undefined)[]): RefCallback<T> {
  return (node) => {
    const detach = refs.map((ref) => attach(ref, node));
    return () => {
      for (const take of detach) take();
    };
  };
}

/** `mergeRefs` kept for as long as both refs stay the same, so React does not detach and attach on every render. */
export function useMergedRefs<T>(a: Ref<T> | undefined, b: Ref<T> | undefined): RefCallback<T> {
  return useMemo(() => mergeRefs(a, b), [a, b]);
}
