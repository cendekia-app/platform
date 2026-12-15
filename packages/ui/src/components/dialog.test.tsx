import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { StrictMode, useState } from "react";
import { describe, expect, it } from "vitest";

import { Button } from "./button";
import {
  Dialog,
  DialogBody,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "./dialog";

function DeleteDialog() {
  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button>Hapus setoran</Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Hapus setoran?</DialogTitle>
          <DialogDescription>Setoran Rp 50.000 dibatalkan dengan entri pembalik.</DialogDescription>
        </DialogHeader>
        <DialogBody>Saldo kelas berubah setelah dihapus.</DialogBody>
        <DialogFooter>
          <DialogClose asChild>
            <Button variant="secondary">Batal</Button>
          </DialogClose>
          <Button variant="danger">Hapus</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

/** A dialog opened from code, with no Radix trigger. */
function EditDialog({
  autoFocusField = false,
  asChild = false,
}: {
  autoFocusField?: boolean;
  asChild?: boolean;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button onClick={() => setOpen(true)}>Ubah</Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent aria-describedby={undefined} asChild={asChild}>
          <section>
            <DialogHeader>
              <DialogTitle>Ubah setoran</DialogTitle>
            </DialogHeader>
            {/* oxlint-disable-next-line jsx-a11y/no-autofocus -- the case under test: a field that takes focus first */}
            {autoFocusField && <input aria-label="Nominal" autoFocus />}
          </section>
        </DialogContent>
      </Dialog>
    </>
  );
}

/** A row that re-renders with a new button when the dialog closes, as a filtered list does. */
function ReplacedRow({ disabledFirst = false }: { disabledFirst?: boolean }) {
  const [open, setOpen] = useState(false);
  const [version, setVersion] = useState(0);
  return (
    <>
      <div data-focus-key="setoran-1" key={version}>
        {disabledFirst && version > 0 && <Button disabled>Terkunci</Button>}
        <Button onClick={() => setOpen(true)}>Setoran 1</Button>
      </div>
      <Dialog
        open={open}
        onOpenChange={(next) => {
          if (!next) setVersion((v) => v + 1);
          setOpen(next);
        }}
      >
        <DialogContent aria-describedby={undefined}>
          <DialogHeader>
            <DialogTitle>Detail setoran</DialogTitle>
          </DialogHeader>
        </DialogContent>
      </Dialog>
    </>
  );
}

function openDialog() {
  const trigger = screen.getByRole("button", { name: "Hapus setoran" });
  trigger.focus();
  fireEvent.click(trigger);
  return { trigger, dialog: screen.getByRole("dialog") };
}

describe("Dialog", () => {
  it("opens from its trigger, named by its title and described by its description", () => {
    render(<DeleteDialog />);
    const { dialog } = openDialog();
    expect(dialog).toHaveAccessibleName("Hapus setoran?");
    expect(dialog).toHaveAccessibleDescription(
      "Setoran Rp 50.000 dibatalkan dengan entri pembalik.",
    );
    expect(dialog).toContainElement(document.activeElement as HTMLElement);
  });

  it("closes on Escape and returns focus to the trigger", async () => {
    render(<DeleteDialog />);
    const { trigger, dialog } = openDialog();
    fireEvent.keyDown(dialog, { key: "Escape" });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    await waitFor(() => expect(trigger).toHaveFocus());
  });

  it("closes from the labelled close button and from a footer action", async () => {
    render(<DeleteDialog />);
    const { trigger } = openDialog();
    fireEvent.click(screen.getByRole("button", { name: "Tutup" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    await waitFor(() => expect(trigger).toHaveFocus());

    openDialog();
    fireEvent.click(screen.getByRole("button", { name: "Batal" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("traps focus: Tab from the last control wraps to the first", () => {
    render(<DeleteDialog />);
    const { dialog } = openDialog();
    const last = screen.getByRole("button", { name: "Hapus" });
    last.focus();
    fireEvent.keyDown(dialog, { key: "Tab" });
    expect(screen.getByRole("button", { name: "Tutup" })).toHaveFocus();
  });

  it("leaves focus where the person put it when a non-modal dialog closes from outside", async () => {
    render(
      <>
        <Dialog modal={false}>
          <DialogTrigger asChild>
            <Button>Catatan</Button>
          </DialogTrigger>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>Catatan kelas</DialogTitle>
            </DialogHeader>
          </DialogContent>
        </Dialog>
        <input aria-label="Cari siswa" />
      </>,
    );
    const opener = screen.getByRole("button", { name: "Catatan" });
    opener.focus();
    fireEvent.click(opener);
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    const search = screen.getByRole("textbox", { name: "Cari siswa" });
    fireEvent.pointerDown(search);
    search.focus();
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    // Radix hands focus back in a timeout after the content unmounts, so wait for it before checking.
    await act(() => new Promise((resolve) => setTimeout(resolve, 20)));
    expect(search).toHaveFocus();
  });

  it("keeps the close button 44 px for a coarse pointer", () => {
    render(<DeleteDialog />);
    openDialog();
    expect(screen.getByRole("button", { name: "Tutup" })).toHaveClass(
      "size-11",
      "pointer-fine:size-9",
    );
  });

  it("returns focus to the opener when the dialog is opened from code", async () => {
    render(<EditDialog />);
    const opener = screen.getByRole("button", { name: "Ubah" });
    opener.focus();
    fireEvent.click(opener);
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    await waitFor(() => expect(opener).toHaveFocus());
  });

  it("returns focus to the opener of a code-opened dialog whose field takes focus first", async () => {
    render(<EditDialog autoFocusField />);
    const opener = screen.getByRole("button", { name: "Ubah" });
    opener.focus();
    fireEvent.click(opener);
    await waitFor(() => expect(screen.getByLabelText("Nominal")).toHaveFocus());
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    await waitFor(() => expect(opener).toHaveFocus());
  });

  it("keeps the opener when StrictMode replays the content's effects after a field took focus", async () => {
    render(
      <StrictMode>
        <EditDialog autoFocusField />
      </StrictMode>,
    );
    const opener = screen.getByRole("button", { name: "Ubah" });
    opener.focus();
    fireEvent.click(opener);
    await waitFor(() => expect(screen.getByLabelText("Nominal")).toHaveFocus());
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    await waitFor(() => expect(opener).toHaveFocus());
  });

  it("renders its own element with asChild and still returns focus to the opener", async () => {
    render(<EditDialog autoFocusField asChild />);
    const opener = screen.getByRole("button", { name: "Ubah" });
    opener.focus();
    fireEvent.click(opener);
    const dialog = await screen.findByRole("dialog");
    expect(dialog.tagName).toBe("SECTION");
    await waitFor(() => expect(screen.getByLabelText("Nominal")).toHaveFocus());
    fireEvent.keyDown(dialog, { key: "Escape" });
    await waitFor(() => expect(opener).toHaveFocus());
  });

  it("returns focus to the row with the same focus key when the opener is gone", async () => {
    render(<ReplacedRow />);
    const opener = screen.getByRole("button", { name: "Setoran 1" });
    opener.focus();
    fireEvent.click(opener);
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    const replacement = screen.getByRole("button", { name: "Setoran 1" });
    expect(replacement).not.toBe(opener);
    await waitFor(() => expect(replacement).toHaveFocus());
  });

  it("skips a disabled control in the replacement row and focuses the next one", async () => {
    render(<ReplacedRow disabledFirst />);
    const opener = screen.getByRole("button", { name: "Setoran 1" });
    opener.focus();
    fireEvent.click(opener);
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    const replacement = screen.getByRole("button", { name: "Setoran 1" });
    expect(screen.getByRole("button", { name: "Terkunci" })).toBeDisabled();
    await waitFor(() => expect(replacement).toHaveFocus());
  });
});
