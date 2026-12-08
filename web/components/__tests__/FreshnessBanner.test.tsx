import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { FreshnessBanner } from "@/components/shared/FreshnessBanner";

describe("FreshnessBanner", () => {
  it("displays stale warning and partial collection errors visibly", () => {
    render(
      <FreshnessBanner
        freshness={{
          syncedAt: new Date().toISOString(),
          stale: true,
          connectionState: "reconnecting",
          partialErrors: [{ resource: "ingresses", message: "forbidden by RBAC", code: "forbidden" }],
        }}
      />,
    );
    expect(screen.getByText(/Stale data warning/i)).toBeInTheDocument();
    expect(screen.getByText(/ingresses/)).toBeInTheDocument();
    expect(screen.getByText(/forbidden by RBAC/)).toBeInTheDocument();
  });
});

