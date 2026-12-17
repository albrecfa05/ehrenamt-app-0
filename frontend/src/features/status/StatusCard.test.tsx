import { render, screen } from "@testing-library/react";

import { Providers } from "../../app/Providers";
import { StatusCard } from "./StatusCard";

function mockFetch(status: number, body: unknown) {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(JSON.stringify(body), { status })));
}

afterEach(() => vi.unstubAllGlobals());

describe("StatusCard", () => {
  it("shows backend and database as reachable", async () => {
    mockFetch(200, { status: "ok", database: "ok" });
    render(<StatusCard />, { wrapper: Providers });

    expect(await screen.findByText("Backend: erreichbar")).toBeInTheDocument();
    expect(screen.getByText("Datenbank: erreichbar")).toBeInTheDocument();
  });

  it("shows the database as unreachable when the backend reports it", async () => {
    mockFetch(503, { status: "degraded", database: "unreachable" });
    render(<StatusCard />, { wrapper: Providers });

    expect(await screen.findByText("Datenbank: nicht erreichbar")).toBeInTheDocument();
  });
});
