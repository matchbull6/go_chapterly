// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { fetchClient } from "@/lib/api/client";

import { hasSessionCookie, useSession } from "./use-session";

const user = { id: "u1", username: "jane" };

afterEach(() => {
  cleanup();
  document.cookie = "has_session=; max-age=0";
});

function wrapper({ children }: { children: ReactNode }) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}

function mockMe(status: number) {
  return vi.spyOn(fetchClient, "GET").mockResolvedValue({
    data: status === 200 ? user : undefined,
    error: status === 200 ? undefined : { code: "UNAUTHORIZED" },
    response: new Response(null, { status }),
  } as never);
}

describe("hasSessionCookie", () => {
  it.each([
    ["", false],
    ["has_session=1", true],
    ["theme=dark; has_session=1; NEXT_LOCALE=ru", true],
    ["has_session=", false],
    ["not_has_session=1", false],
  ])("%j → %s", (cookie, expected) => {
    expect(hasSessionCookie(cookie)).toBe(expected);
  });
});

describe("useSession", () => {
  it("skips the request without the session cookie", async () => {
    const get = mockMe(200);
    const { result } = renderHook(() => useSession(), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toBeNull();
    expect(get).not.toHaveBeenCalled();
  });

  it("loads the user with the session cookie", async () => {
    document.cookie = "has_session=1";
    const get = mockMe(200);
    const { result } = renderHook(() => useSession(), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toEqual(user);
    expect(get).toHaveBeenCalledWith("/users/me");
  });

  it.each([
    [401, "the session is gone"],
    [403, "the user is banned"],
  ])("returns null on %i when %s", async (status) => {
    document.cookie = "has_session=1";
    mockMe(status);
    const { result } = renderHook(() => useSession(), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toBeNull();
  });
});
