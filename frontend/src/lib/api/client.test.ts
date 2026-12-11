import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

const origin = "http://localhost";
const api = `${origin}/api/v1`;

class BrowserRequest extends Request {
  constructor(input: RequestInfo | URL, init?: RequestInit) {
    super(typeof input === "string" ? new URL(input, origin) : input, init);
  }
}

const server = setupServer();
const calls: string[] = [];

server.events.on("request:start", ({ request }) => {
  const path = new URL(request.url).pathname.replace("/api/v1", "");
  calls.push(`${request.method} ${path}`);
});

beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

beforeEach(() => {
  calls.length = 0;
  vi.stubGlobal("Request", BrowserRequest);
  vi.resetModules();
});

async function loadSignOut() {
  const { signOut } = await import("./client");
  return signOut;
}

describe("signOut", () => {
  it("logs out", async () => {
    server.use(
      http.post(
        `${api}/auth/logout`,
        () => new HttpResponse(null, { status: 204 }),
      ),
    );
    const signOut = await loadSignOut();

    await signOut();

    expect(calls).toEqual(["POST /auth/logout"]);
  });

  it("ignores a failed logout request", async () => {
    server.use(http.post(`${api}/auth/logout`, () => HttpResponse.error()));
    const signOut = await loadSignOut();

    await expect(signOut()).resolves.toBeUndefined();
  });
});
