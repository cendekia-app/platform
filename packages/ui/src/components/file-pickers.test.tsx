import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { FileDrop } from "./file-drop";
import { ImagePicker } from "./image-picker";

const pdf = new File(["%PDF"], "nota.pdf", { type: "application/pdf" });
const text = new File(["x"], "catatan.txt", { type: "text/plain" });
const png = new File(["png"], "logo.png", { type: "image/png" });
const input = () => document.querySelector<HTMLInputElement>('input[type="file"]')!;
const slot = (name: string) => document.querySelector(`[data-slot="${name}"]`)!;
const dropped = (...files: File[]) => ({ dataTransfer: { files, types: ["Files"] } });

beforeEach(() => {
  URL.createObjectURL = vi.fn<() => string>(() => "blob:picture");
  URL.revokeObjectURL = vi.fn<() => void>();
});

describe("FileDrop", () => {
  it("keeps the good files of a drop and names the one it refuses", () => {
    const onFiles = vi.fn<(files: File[]) => void>();
    render(<FileDrop files={[]} onFiles={onFiles} />);
    fireEvent.drop(slot("file-drop"), dropped(text, pdf));
    expect(onFiles).toHaveBeenCalledWith([pdf]);
    expect(screen.getByRole("alert")).toHaveTextContent("catatan.txt bukan jenis berkas");
  });

  it("refuses a file above the limit", () => {
    const onFiles = vi.fn<(files: File[]) => void>();
    render(<FileDrop files={[]} onFiles={onFiles} maxBytes={2} />);
    fireEvent.change(input(), { target: { files: [pdf] } });
    expect(onFiles).not.toHaveBeenCalled();
    expect(screen.getByRole("alert")).toHaveTextContent("nota.pdf lebih besar dari");
  });

  it("replaces a single file and brings the zone back once it is removed", () => {
    const onFiles = vi.fn<(files: File[]) => void>();
    const next = new File(["%PDF2"], "baru.pdf", { type: "application/pdf" });
    render(<FileDrop multiple={false} files={[pdf]} onFiles={onFiles} />);
    expect(screen.queryByRole("button", { name: /seret/ })).toBeNull();
    fireEvent.change(input(), { target: { files: [next] } });
    expect(onFiles).toHaveBeenLastCalledWith([next]);
    fireEvent.click(screen.getByRole("button", { name: "Hapus nota.pdf" }));
    expect(onFiles).toHaveBeenLastCalledWith([]);
  });

  it("takes nothing while disabled", () => {
    const onFiles = vi.fn<(files: File[]) => void>();
    render(<FileDrop disabled files={[]} onFiles={onFiles} />);
    fireEvent.drop(slot("file-drop"), dropped(pdf));
    expect(onFiles).not.toHaveBeenCalled();
  });
});

describe("ImagePicker", () => {
  const props = { alt: "Logo", action: "Pilih logo", hint: "PNG atau JPEG" };

  it("shows the chosen picture while it is sent, then the saved one", () => {
    const onPick = vi.fn<(file: File) => void>();
    const view = render(<ImagePicker {...props} onPick={onPick} />);
    fireEvent.drop(slot("image-picker"), dropped(png));
    expect(onPick).toHaveBeenCalledWith(png);
    view.rerender(<ImagePicker {...props} busy onPick={onPick} />);
    expect(screen.getByRole("img", { name: "Logo" })).toHaveAttribute("src", "blob:picture");
    view.rerender(<ImagePicker {...props} value="/logo.png" onPick={onPick} />);
    expect(screen.getByRole("img", { name: "Logo" })).toHaveAttribute("src", "/logo.png");
  });

  it("says what went wrong in place of the hint and ties it to the button", () => {
    render(<ImagePicker {...props} error="Logo terlalu besar" onPick={vi.fn<() => void>()} />);
    expect(screen.queryByText("PNG atau JPEG")).toBeNull();
    expect(screen.getByRole("alert")).toHaveTextContent("Logo terlalu besar");
    expect(screen.getByRole("button", { name: "Pilih logo" })).toHaveAccessibleDescription(
      "Logo terlalu besar",
    );
  });
});
