import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Avatar, OrgAvatar } from "./avatar";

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
});

describe("OrgAvatar", () => {
  it("is decorative, since the name is written beside it", () => {
    const { container } = render(<OrgAvatar name="SD Bina Bangsa" />);
    expect(container.firstElementChild).toHaveAttribute("aria-hidden", "true");
    expect(container.textContent).toBe("");
  });
});
