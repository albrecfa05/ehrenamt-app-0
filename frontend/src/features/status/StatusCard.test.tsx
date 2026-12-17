import { render, screen } from "@testing-library/react";

import { Providers } from "../../app/Providers";
import { StatusCard } from "./StatusCard";

function mockFetch(impl: () => Promise<Response>) {
  vi.stubGlobal("fetch", vi.fn(impl));
}

const json = (status: number, body: unknown) => () => Promise.resolve(new Response(JSON.stringify(body), { status }));

afterEach(() => vi.unstubAllGlobals());

describe("StatusCard", () => {
  it("shows backend and database as reachable", async () => {
    mockFetch(json(200, { status: "ok", database: "ok" }));
    render(<StatusCard />, { wrapper: Providers });

    expect(await screen.findByText("Backend: erreichbar")).toBeInTheDocument();
    expect(screen.getByText("Datenbank: erreichbar")).toBeInTheDocument();
  });

  it("keeps the backend reachable when only the database is down", async () => {
    mockFetch(json(503, { status: "degraded", database: "unreachable" }));
    render(<StatusCard />, { wrapper: Providers });

    expect(await screen.findByText("Datenbank: nicht erreichbar")).toBeInTheDocument();
    expect(screen.getByText("Backend: erreichbar")).toBeInTheDocument();
  });

  it("shows both as unreachable when the request fails", async () => {
    mockFetch(() => Promise.reject(new TypeError("network")));
    render(<StatusCard />, { wrapper: Providers });

    expect(await screen.findByText("Backend: nicht erreichbar")).toBeInTheDocument();
    expect(screen.getByText("Datenbank: nicht erreichbar")).toBeInTheDocument();
  });
});
