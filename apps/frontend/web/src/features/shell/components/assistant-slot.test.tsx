import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";

import { reporter } from "~/lib/reporter";

import type { Conversation } from "../hooks/use-conversation";
import { AssistantSlot } from "./assistant-slot";

const conversation = {} as Conversation;
const Panel = () => <p>Kia</p>;

/** Something else in the shell that holds state in memory, like the unconfirmed deposits. */
function Held() {
  const [text, setText] = useState("");
  return <input aria-label="held" value={text} onChange={(e) => setText(e.target.value)} />;
}

describe("AssistantSlot", () => {
  it("keeps a failed load inside the panel, so the rest of the shell and its memory stay, and retries it", async () => {
    vi.spyOn(reporter, "capture").mockImplementation(() => {});
    vi.spyOn(console, "error").mockImplementation(() => {});
    const load = vi
      .fn<() => Promise<{ AssistantPanel: typeof Panel }>>()
      .mockRejectedValueOnce(new TypeError("Failed to fetch dynamically imported module"))
      .mockResolvedValue({ AssistantPanel: Panel });
    render(
      <>
        <Held />
        <AssistantSlot load={load} onClose={() => {}} conversation={conversation} />
      </>,
    );
    fireEvent.change(screen.getByLabelText("held"), { target: { value: "Setoran 10.000" } });

    const retry = await screen.findByRole("button", { name: m.error_retry() });
    expect(screen.getByLabelText("held")).toHaveValue("Setoran 10.000");

    fireEvent.click(retry);
    expect(await screen.findByText("Kia")).toBeInTheDocument();
    expect(load).toHaveBeenCalledTimes(2);
    expect(screen.getByLabelText("held")).toHaveValue("Setoran 10.000");
  });
});
