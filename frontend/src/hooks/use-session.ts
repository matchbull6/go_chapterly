import { useQuery, useQueryClient } from "@tanstack/react-query";

import { fetchClient } from "@/lib/api/client";
import type { components } from "@/lib/api/schema";

export type User = components["schemas"]["User"];

const sessionKey = ["session"] as const;

async function fetchSessionUser(): Promise<User | null> {
  const { data, response } = await fetchClient.GET("/users/me");
  if (response.status === 401) return null;
  if (!data) throw new Error(`GET /users/me failed: ${response.status}`);
  return data;
}

export function useSession() {
  return useQuery({ queryKey: sessionKey, queryFn: fetchSessionUser });
}

export function useSetSessionUser() {
  const queryClient = useQueryClient();
  return (user: User) => queryClient.setQueryData(sessionKey, user);
}
