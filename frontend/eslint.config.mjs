import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTs from "eslint-config-next/typescript";
import simpleImportSort from "eslint-plugin-simple-import-sort";

const i18nNavigationMessage =
  "Use the locale-aware version from @/i18n/navigation.";

const palette =
  "slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose";
const rawColor = `/-(${palette})-[0-9]{2,3}(?![0-9a-z-])|(?<!font)-(black|white)(?![0-9a-z-])|-[[](#|(rgba?|hsla?|oklch|oklab|lab|lch)[(])/`;
const rawColorMessage =
  "Use theme color tokens (text-muted-foreground, bg-primary, ...) instead of raw colors.";

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  {
    plugins: { "simple-import-sort": simpleImportSort },
    rules: {
      "simple-import-sort/imports": [
        "error",
        {
          groups: [["^node:", "^@?\\w"], ["^@/"], ["^\\."], ["^\\u0000"]],
        },
      ],
      "simple-import-sort/exports": "error",
      "no-restricted-imports": [
        "error",
        {
          paths: [
            { name: "next/link", message: i18nNavigationMessage },
            {
              name: "next/navigation",
              importNames: [
                "redirect",
                "permanentRedirect",
                "useRouter",
                "usePathname",
              ],
              message: i18nNavigationMessage,
            },
          ],
        },
      ],
      "no-restricted-syntax": [
        "error",
        { selector: `Literal[value=${rawColor}]`, message: rawColorMessage },
        {
          selector: `TemplateElement[value.raw=${rawColor}]`,
          message: rawColorMessage,
        },
      ],
    },
  },
  globalIgnores([".next/**", "out/**", "build/**", "next-env.d.ts"]),
]);

export default eslintConfig;
