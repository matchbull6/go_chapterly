import { useQuery, useQueryClient } from "@tanstack/react-query";

import { fetchClient } from "@/lib/api/client";
import type { components } from "@/lib/api/schema";

export type User = components["schemas"]["User"];

const sessionKey = ["session"] as const;

export function hasSessionCookie(cookie: string) {
  return cookie.split("; ").includes("has_session=1");
}

async function fetchSessionUser(): Promise<User | null> {
  if (!hasSessionCookie(document.cookie)) return null;
  const { data, response } = await fetchClient.GET("/users/me");
  if (response.status === 401 || response.status === 403) return null;
  if (!data) throw new Error(`GET /users/me failed: ${response.status}`);
  return data;
}

export function useSession() {
  return useQuery({ queryKey: sessionKey, queryFn: fetchSessionUser });
}

export function useSetSessionUser() {
  const queryClient = useQueryClient();
  return async (user: User) => {
    await queryClient.cancelQueries({ queryKey: sessionKey });
    queryClient.setQueryData(sessionKey, user);
  };
}
