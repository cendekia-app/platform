import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "./alert-dialog";
import { Button } from "./button";

function DeleteConfirmation({ onDelete }: { onDelete: () => void }) {
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button variant="destructive">Hapus setoran</Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Hapus setoran?</AlertDialogTitle>
          <AlertDialogDescription>Saldo kelas berkurang Rp 50.000.</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button variant="secondary">Batal</Button>
          </AlertDialogCancel>
          <AlertDialogAction asChild>
            <Button variant="destructive" onClick={onDelete}>
              Hapus
            </Button>
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

function open() {
  const trigger = screen.getByRole("button", { name: "Hapus setoran" });
  trigger.focus();
  fireEvent.click(trigger);
  return { trigger, dialog: screen.getByRole("alertdialog") };
}

describe("AlertDialog", () => {
  it("opens as a named, described alert dialog with focus on Cancel", () => {
    render(<DeleteConfirmation onDelete={vi.fn<() => void>()} />);
    const { dialog } = open();
    expect(dialog).toHaveAccessibleName("Hapus setoran?");
    expect(dialog).toHaveAccessibleDescription("Saldo kelas berkurang Rp 50.000.");
    expect(screen.getByRole("button", { name: "Batal" })).toHaveFocus();
  });

  it("cancels on Escape and returns focus to the trigger", async () => {
    const onDelete = vi.fn<() => void>();
    render(<DeleteConfirmation onDelete={onDelete} />);
    const { trigger, dialog } = open();
    fireEvent.keyDown(dialog, { key: "Escape" });
    expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument();
    expect(onDelete).not.toHaveBeenCalled();
    await waitFor(() => expect(trigger).toHaveFocus());
  });

  it("runs the action and closes", async () => {
    const onDelete = vi.fn<() => void>();
    render(<DeleteConfirmation onDelete={onDelete} />);
    const { trigger } = open();
    fireEvent.click(screen.getByRole("button", { name: "Hapus" }));
    expect(onDelete).toHaveBeenCalledOnce();
    expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument();
    await waitFor(() => expect(trigger).toHaveFocus());
  });

  it("traps focus between its two choices", () => {
    render(<DeleteConfirmation onDelete={vi.fn<() => void>()} />);
    const { dialog } = open();
    screen.getByRole("button", { name: "Hapus" }).focus();
    fireEvent.keyDown(dialog, { key: "Tab" });
    expect(screen.getByRole("button", { name: "Batal" })).toHaveFocus();
  });
});
