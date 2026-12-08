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
const user = { id: "u1", username: "jane" };

const me = "GET /users/me";
const refresh = "POST /auth/refresh";
const login = "POST /auth/login";
const logout = "POST /auth/logout";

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

function unauthorized() {
  return HttpResponse.json({ code: "UNAUTHORIZED" }, { status: 401 });
}

function noContent() {
  return new HttpResponse(null, { status: 204 });
}

function meExpiresOnce() {
  let first = true;
  return http.get(`${api}/users/me`, () => {
    if (first) {
      first = false;
      return unauthorized();
    }
    return HttpResponse.json(user);
  });
}

const refreshOk = () => http.post(`${api}/auth/refresh`, noContent);

const refreshRejected = (status: number) =>
  http.post(`${api}/auth/refresh`, () =>
    HttpResponse.json({ code: "UNAUTHORIZED" }, { status }),
  );

const refreshServerError = () =>
  http.post(`${api}/auth/refresh`, () =>
    HttpResponse.json({ code: "INTERNAL" }, { status: 500 }),
  );

const refreshNetworkError = () =>
  http.post(`${api}/auth/refresh`, () => HttpResponse.error());

const refreshHangs = () =>
  http.post(`${api}/auth/refresh`, () => new Promise<Response>(() => {}));

const refreshWaitsFor = (gate: Promise<void>) =>
  http.post(`${api}/auth/refresh`, async () => {
    await gate;
    return noContent();
  });

const loginRejected = () =>
  http.post(`${api}/auth/login`, () =>
    HttpResponse.json({ code: "INVALID_CREDENTIALS" }, { status: 401 }),
  );

const logoutOk = () => http.post(`${api}/auth/logout`, noContent);

const logoutNetworkError = () =>
  http.post(`${api}/auth/logout`, () => HttpResponse.error());

function loadClient() {
  return import("./client");
}

describe("refresh on 401", () => {
  it("refreshes the session and retries the request", async () => {
    server.use(meExpiresOnce(), refreshOk());
    const { fetchClient } = await loadClient();

    const { data, response } = await fetchClient.GET("/users/me");

    expect(response.status).toBe(200);
    expect(data).toEqual(user);
    expect(calls).toEqual([me, refresh, me]);
  });

  it.each([401, 403])(
    "returns the original 401 when refresh answers %i",
    async (status) => {
      server.use(meExpiresOnce(), refreshRejected(status));
      const { fetchClient } = await loadClient();

      const { response } = await fetchClient.GET("/users/me");

      expect(response.status).toBe(401);
      expect(calls).toEqual([me, refresh]);
    },
  );

  it("throws when refresh fails with a server error", async () => {
    server.use(meExpiresOnce(), refreshServerError());
    const { fetchClient } = await loadClient();

    await expect(fetchClient.GET("/users/me")).rejects.toThrow(
      "POST /auth/refresh failed: 500",
    );
  });

  it("throws when refresh fails with a network error", async () => {
    server.use(meExpiresOnce(), refreshNetworkError());
    const { fetchClient } = await loadClient();

    await expect(fetchClient.GET("/users/me")).rejects.toThrow();
    expect(calls).toEqual([me, refresh]);
  });

  it("shares one refresh between parallel requests", async () => {
    let expired = true;
    server.use(
      http.get(`${api}/users/me`, () =>
        expired ? unauthorized() : HttpResponse.json(user),
      ),
      http.post(`${api}/auth/refresh`, async () => {
        await new Promise((resolve) => setTimeout(resolve, 20));
        expired = false;
        return noContent();
      }),
    );
    const { fetchClient } = await loadClient();

    const results = await Promise.all([
      fetchClient.GET("/users/me"),
      fetchClient.GET("/users/me"),
      fetchClient.GET("/users/me"),
    ]);

    expect(results.map((r) => r.response.status)).toEqual([200, 200, 200]);
    expect(calls.filter((c) => c === refresh)).toHaveLength(1);
    expect(calls.filter((c) => c === me)).toHaveLength(6);
  });

  it("does not refresh for auth endpoints", async () => {
    server.use(loginRejected(), refreshOk());
    const { fetchClient } = await loadClient();

    const { response } = await fetchClient.POST("/auth/login", {
      body: { login: "jane", password: "password" },
    });

    expect(response.status).toBe(401);
    expect(calls).toEqual([login]);
  });
});

describe("signOut", () => {
  it("logs out and stops refreshing afterwards", async () => {
    server.use(logoutOk(), meExpiresOnce(), refreshOk());
    const { fetchClient, signOut } = await loadClient();

    await signOut();
    const { response } = await fetchClient.GET("/users/me");

    expect(response.status).toBe(401);
    expect(calls).toEqual([logout, me]);
  });

  it("waits for a running refresh before logging out", async () => {
    const gate = Promise.withResolvers<void>();
    server.use(logoutOk(), meExpiresOnce(), refreshWaitsFor(gate.promise));
    const { fetchClient, signOut } = await loadClient();

    const pending = fetchClient.GET("/users/me");
    await vi.waitFor(() => expect(calls).toContain(refresh));
    const done = signOut();
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(calls).not.toContain(logout);

    gate.resolve();
    await done;
    await pending;

    expect(calls).toContain(logout);
  });

  it("does not wait for a hanging refresh longer than the bound", async () => {
    server.use(logoutOk(), meExpiresOnce(), refreshHangs());
    const { fetchClient, signOut } = await loadClient();

    void fetchClient.GET("/users/me");
    await vi.waitFor(() => expect(calls).toContain(refresh));
    vi.useFakeTimers({ toFake: ["setTimeout"] });
    try {
      const done = signOut();
      await vi.advanceTimersByTimeAsync(3000);
      await done;
    } finally {
      vi.useRealTimers();
    }

    expect(calls).toContain(logout);
  });

  it("ignores a failed logout request", async () => {
    server.use(logoutNetworkError());
    const { signOut } = await loadClient();

    await expect(signOut()).resolves.toBeUndefined();
  });
});
