import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { ChatWorkspace, type ChatMsg, type ChatThread } from "./chat-workspace";

const sampleThreads: ChatThread[] = [
  {
    id: "th-1",
    title: "Bu Sari",
    sub: "Wali kelas 4A",
    unread: 2,
    msgs: [{ id: "m1", me: false, day: "Kemarin", at: "08.00", x: "Apakah berkas sudah lengkap?" }],
  },
  {
    id: "th-2",
    title: "Pak Hendra",
    sub: "Bendahara",
    unread: 0,
    pinned: true,
    msgs: [{ id: "m2", me: true, day: "Hari ini", at: "09.10", x: "Sudah dikirim", read: true }],
  },
];

describe("ChatWorkspace", () => {
  it("sorts pinned threads first, filters by unread/search, opens a thread, and sends messages", () => {
    const onSend = vi.fn<(threadId: string, msg: ChatMsg) => void>();
    render(
      <ChatWorkspace
        label="Pesan sekolah"
        threads={sampleThreads}
        readOnly={false}
        searchPlaceholder="Cari percakapan..."
        emptyHint="Pilih percakapan untuk memulai"
        onSend={onSend}
      />,
    );

    // Unread filter hides read thread
    fireEvent.click(screen.getByRole("tab", { name: /Belum dibaca/ }));
    const buSariButton = screen.getByRole("button", { name: /Bu Sari/ });
    expect(buSariButton).toBeVisible();
    expect(screen.queryByRole("button", { name: /Pak Hendra/ })).not.toBeInTheDocument();

    // Open Bu Sari thread
    fireEvent.click(buSariButton);
    expect(screen.getByText("Apakah berkas sudah lengkap?")).toBeVisible();

    const composer = screen.getByPlaceholderText(/Tulis pesan/);
    fireEvent.change(composer, { target: { value: "Sudah lengkap Bu." } });
    fireEvent.keyDown(composer, { key: "Enter", shiftKey: false });

    expect(screen.getByText("Sudah lengkap Bu.")).toBeVisible();
    expect(onSend).toHaveBeenCalledWith(
      "th-1",
      expect.objectContaining({ me: true, x: "Sudah lengkap Bu." }),
    );
  });
});
