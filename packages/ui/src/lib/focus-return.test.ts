import { render, renderHook } from "@testing-library/react";
import { createElement } from "react";
import { afterEach, describe, expect, it } from "vitest";

import { FocusOpener, useFocusReturn } from "./focus-return";

/** An opener button and a field outside the overlay, with the opener focused as the overlay opens. */
function setUp() {
  const opener = document.createElement("button");
  const field = document.createElement("input");
  document.body.append(opener, field);
  opener.focus();
  const { result } = renderHook(() => useFocusReturn());
  result.current.onOpenAutoFocus();
  return { focus: result.current, opener, field };
}

describe("useFocusReturn", () => {
  afterEach(() => document.body.replaceChildren());

  it("records a new opener when the content remounts before any close handler ran", () => {
    const first = document.createElement("button");
    const second = document.createElement("button");
    document.body.append(first, second);
    const { result } = renderHook(() => useFocusReturn());
    first.focus();
    const view = render(createElement(FocusOpener, { focusReturn: result.current }));
    view.unmount();
    second.focus();
    render(createElement(FocusOpener, { focusReturn: result.current }));
    second.blur();
    result.current.onCloseAutoFocus(
      new Event("focusScope.autoFocusOnUnmount", { cancelable: true }),
    );
    expect(second).toHaveFocus();
  });

  it("keeps a reopening's opener when the earlier close handler runs after it", () => {
    const first = document.createElement("button");
    const row = document.createElement("div");
    row.dataset.focusKey = "setoran-2";
    const second = document.createElement("button");
    row.append(second);
    document.body.append(first, row);
    const { result } = renderHook(() => useFocusReturn());
    first.focus();
    render(createElement(FocusOpener, { focusReturn: result.current })).unmount();
    second.focus();
    render(createElement(FocusOpener, { focusReturn: result.current }));
    result.current.onCloseAutoFocus(
      new Event("focusScope.autoFocusOnUnmount", { cancelable: true }),
    );
    const replacement = document.createElement("button");
    row.replaceChildren(replacement);
    result.current.onCloseAutoFocus(
      new Event("focusScope.autoFocusOnUnmount", { cancelable: true }),
    );
    expect(replacement).toHaveFocus();
  });

  it("returns focus to the opener when the overlay closes", () => {
    const { focus, opener } = setUp();
    opener.blur();
    const event = new Event("focusScope.autoFocusOnUnmount", { cancelable: true });
    focus.onCloseAutoFocus(event);
    expect(opener).toHaveFocus();
    expect(event.defaultPrevented).toBe(true);
  });

  it("still returns focus after a press outside that left nothing focused, as a modal overlay does", () => {
    const { focus, opener } = setUp();
    focus.onInteractOutside();
    opener.blur();
    focus.onCloseAutoFocus(new Event("focusScope.autoFocusOnUnmount", { cancelable: true }));
    expect(opener).toHaveFocus();
  });

  it("leaves focus on what the person moved to outside a non-modal overlay", () => {
    const { focus, field } = setUp();
    focus.onInteractOutside();
    field.focus();
    const event = new Event("focusScope.autoFocusOnUnmount", { cancelable: true });
    focus.onCloseAutoFocus(event);
    expect(field).toHaveFocus();
    expect(event.defaultPrevented).toBe(false);
  });

  it("goes to the opener's row when a list update gave the opener's node to another record", () => {
    const row = document.createElement("div");
    row.dataset.focusKey = "deposit-a";
    const opener = document.createElement("button");
    row.append(opener);
    document.body.append(row);
    opener.focus();
    const { result } = renderHook(() => useFocusReturn());
    result.current.onOpenAutoFocus();

    // The list re-rendered: the same nodes now show deposit B, and deposit A moved to a new row.
    row.dataset.focusKey = "deposit-b";
    const moved = document.createElement("div");
    moved.dataset.focusKey = "deposit-a";
    const movedButton = document.createElement("button");
    moved.append(movedButton);
    document.body.append(moved);
    opener.blur();

    result.current.onCloseAutoFocus(
      new Event("focusScope.autoFocusOnUnmount", { cancelable: true }),
    );
    expect(movedButton).toHaveFocus();
  });

  it("keeps Radix from focusing the opener's node once it belongs to another record and the row is gone", () => {
    const row = document.createElement("div");
    row.dataset.focusKey = "deposit-a";
    const opener = document.createElement("button");
    row.append(opener);
    document.body.append(row);
    opener.focus();
    const { result } = renderHook(() => useFocusReturn());
    result.current.onOpenAutoFocus();

    // The same node now shows deposit B, and deposit A left the list.
    row.dataset.focusKey = "deposit-b";
    opener.blur();

    const event = new Event("focusScope.autoFocusOnUnmount", { cancelable: true });
    result.current.onCloseAutoFocus(event);
    expect(event.defaultPrevented).toBe(true);
    expect(opener).not.toHaveFocus();
  });
});
