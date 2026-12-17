import { errorMessage, hasErrorCode } from "./errors";

describe("api errors", () => {
  it("shows the server message for API errors", () => {
    const err = { code: "conflict", message: "Dieser Anmeldename ist bereits vergeben." };
    expect(errorMessage(err)).toBe("Dieser Anmeldename ist bereits vergeben.");
    expect(hasErrorCode(err, "conflict")).toBe(true);
    expect(hasErrorCode(err, "forbidden")).toBe(false);
  });

  it("falls back to a connection message for anything else", () => {
    expect(errorMessage(new TypeError("Failed to fetch"))).toMatch(/nicht erreichbar/);
    expect(hasErrorCode(undefined, "conflict")).toBe(false);
  });
});
