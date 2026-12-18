import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Avatar, AvatarStack, OrgAvatar } from "./avatar";
import { drawPortrait, portraitSpec } from "./avatar-art";

describe("Avatar", () => {
  it("reads the full name to screen readers in place of the initials", () => {
    render(
      <button type="button">
        <Avatar name="Sri Wahyuni" />
      </button>,
    );
    expect(screen.getByRole("button", { name: "Sri Wahyuni" })).toBeInTheDocument();
  });

  it.each([
    ["Sri Wahyuni", "SW"],
    ["Yusuf", "Y"],
    ["  dewi  ayu   lestari ", "DL"],
    ["𠮷田 太郎", "𠮷太"],
    ["𠮷田 太郎", "𠮷太"],
  ])("shows the initials of %j", (name, initials) => {
    const { container } = render(<Avatar name={name} />);
    expect(container.querySelector('[aria-hidden="true"]')).toHaveTextContent(
      new RegExp(`^${initials}$`),
    );
  });

  it("loads no image", () => {
    const { container } = render(<Avatar name="Sri Wahyuni" />);
    expect(container.querySelector("img")).toBeNull();
  });

  it("can be hidden when the name is already written beside it", () => {
    render(
      <button type="button">
        <Avatar name="Sri Wahyuni" aria-hidden="true" />
        Sri Wahyuni
      </button>,
    );
    expect(screen.getByRole("button", { name: "Sri Wahyuni" })).toBeInTheDocument();
  });

  it("renders deterministic illustrated SVG portrait art by default and supports initials fallback", () => {
    const { container, rerender } = render(<Avatar name="Sri Wahyuni" />);
    expect(container.querySelector('[data-slot="avatar-art"]')).toBeInTheDocument();
    expect(portraitSpec("Sri Wahyuni")).toEqual(portraitSpec("sri wahyuni"));
    expect(drawPortrait("Sri Wahyuni")).toMatch(/^data:image\/svg\+xml;utf8,/);

    rerender(<Avatar name="Sri Wahyuni" variant="initials" />);
    expect(container.querySelector('[data-slot="avatar-art"]')).toBeNull();
  });
});

describe("AvatarStack", () => {
  it("renders up to max avatars and an overflow counter", () => {
    render(<AvatarStack names={["Ani", "Budi", "Citra", "Dedi", "Eka"]} max={3} />);
    expect(screen.getByText("+2")).toBeInTheDocument();
  });
});

describe("OrgAvatar", () => {
  it("is decorative, since the name is written beside it", () => {
    const { container } = render(<OrgAvatar name="SD Bina Bangsa" />);
    expect(container.firstElementChild).toHaveAttribute("aria-hidden", "true");
    expect(container.textContent).toBe("");
  });

  it("supports preview seed prop and sizes", () => {
    const { container } = render(<OrgAvatar seed="Yayasan Cendekia" size="lg" />);
    expect(container.firstElementChild).toHaveAttribute("aria-hidden", "true");
  });
});
