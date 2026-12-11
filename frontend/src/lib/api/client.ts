import createFetchClient from "openapi-fetch";
import createClient from "openapi-react-query";

import type { paths } from "./schema";

export const fetchClient = createFetchClient<paths>({ baseUrl: "/api/v1" });

export const $api = createClient(fetchClient);

export async function signOut() {
  await fetchClient.POST("/auth/logout").catch(() => undefined);
}
