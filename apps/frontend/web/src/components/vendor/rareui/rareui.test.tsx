import { fireEvent, render, screen } from "@testing-library/react";
import { domAnimation, LazyMotion } from "motion/react";
import { describe, expect, it, vi } from "vitest";

import { AnimatedCounter } from "./animated-counter";
import { OtpInput } from "./otp-input";

describe("AnimatedCounter", () => {
  it("renders formatted Indonesian integer and prefix/suffix", () => {
    const { container } = render(
      <LazyMotion features={domAnimation} strict>
        <AnimatedCounter value={1250} prefix="Rp" suffix=" rb" duration={0} />
      </LazyMotion>,
    );
    expect(screen.getByText("1.250")).toBeInTheDocument();
    expect(container).toHaveTextContent(/^Rp.*rb$/);
  });
});

describe("OtpInput", () => {
  it("accepts pasted digits, calls onChange and onComplete, and has Indonesian aria labels", () => {
    const onChange = vi.fn<(val: string) => void>();
    const onComplete = vi.fn<(val: string) => void>();

    render(
      <LazyMotion features={domAnimation} strict>
        <OtpInput length={4} onChange={onChange} onComplete={onComplete} />
      </LazyMotion>,
    );

    const firstSlot = screen.getByLabelText("Digit 1 dari 4");
    fireEvent.paste(firstSlot, {
      clipboardData: { getData: () => "12a34" },
    });

    expect(onChange).toHaveBeenCalledWith("1234");
    expect(onComplete).toHaveBeenCalledWith("1234");
  });

  it("supports backspace navigation to previous slot", () => {
    const onChange = vi.fn<(val: string) => void>();
    render(
      <LazyMotion features={domAnimation} strict>
        <OtpInput length={4} defaultValue="12" onChange={onChange} />
      </LazyMotion>,
    );

    const slot2 = screen.getByLabelText("Digit 2 dari 4");
    fireEvent.keyDown(slot2, { key: "Backspace" });
    expect(onChange).toHaveBeenCalledWith("1");
  });
});
