import { z } from "zod";

const schema = z.object({
  API_URL: z
    .url({ protocol: z.regexes.httpProtocol })
    .default("http://localhost:8080")
    .transform((url) => url.replace(/\/+$/, "")),
});

const result = schema.safeParse(process.env);

if (!result.success) {
  throw new Error(
    `Invalid environment variables:\n${z.prettifyError(result.error)}`,
  );
}

export const env = result.data;
