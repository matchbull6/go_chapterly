import createFetchClient from "openapi-fetch";

import { env } from "@/env";

import type { paths } from "./schema";

export const serverClient = createFetchClient<paths>({
  baseUrl: `${env.API_URL}/api/v1`,
});
