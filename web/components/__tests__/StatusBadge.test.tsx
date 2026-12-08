import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { HealthBadge } from "@/components/shared/StatusBadge";

describe("HealthBadge", () => {
  it("renders unknown as gray with explicit text label, never green/healthy", () => {
    render(<HealthBadge status="unknown" />);
    const el = screen.getByText("Unknown");
    expect(el).toBeInTheDocument();
    expect(el.className).toContain("zinc");
    expect(el.className).not.toContain("emerald");
  });

  it("renders degraded and failing states with text labels", () => {
    render(
      <>
        <HealthBadge status="degraded" />
        <HealthBadge status="failing" />
      </>,
    );
    expect(screen.getByText("Degraded")).toBeInTheDocument();
    expect(screen.getByText("Failing")).toBeInTheDocument();
  });
});

