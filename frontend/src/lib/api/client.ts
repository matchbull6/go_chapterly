import createFetchClient, { type Middleware } from "openapi-fetch";
import createClient from "openapi-react-query";

import type { paths } from "./schema";

const pending = new Map<string, Request>();
let refreshing: Promise<boolean> | null = null;

async function requestRefresh() {
  const { response } = await fetchClient.POST("/auth/refresh");
  if (response.ok) return true;
  if (response.status === 401 || response.status === 403) return false;
  throw new Error(`POST /auth/refresh failed: ${response.status}`);
}

function refreshSession() {
  refreshing ??= requestRefresh().finally(() => {
    refreshing = null;
  });
  return refreshing;
}

const refreshOnUnauthorized: Middleware = {
  onRequest({ request, schemaPath, id }) {
    if (!schemaPath.startsWith("/auth/")) pending.set(id, request.clone());
  },
  async onResponse({ response, id }) {
    const retry = pending.get(id);
    pending.delete(id);
    if (!retry || response.status !== 401) return;
    if (!(await refreshSession())) return;
    return fetch(retry);
  },
  onError({ id }) {
    pending.delete(id);
  },
};

export const fetchClient = createFetchClient<paths>({ baseUrl: "/api/v1" });
fetchClient.use(refreshOnUnauthorized);

export const $api = createClient(fetchClient);
