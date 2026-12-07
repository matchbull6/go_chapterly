export const themes = ["light", "dark", "system"] as const;

export type Theme = (typeof themes)[number];

export const themeStorageKey = "theme";

const darkQuery = "(prefers-color-scheme: dark)";

export function isTheme(value: unknown): value is Theme {
  return themes.includes(value as Theme);
}

export function readTheme(): Theme {
  try {
    const value = localStorage.getItem(themeStorageKey);
    return isTheme(value) ? value : "system";
  } catch {
    return "system";
  }
}

export function systemDarkQuery(): MediaQueryList {
  return window.matchMedia(darkQuery);
}

export function applyTheme(theme: Theme) {
  const dark =
    theme === "dark" || (theme === "system" && systemDarkQuery().matches);
  const root = document.documentElement;
  root.classList.toggle("dark", dark);
  root.style.colorScheme = dark ? "dark" : "light";
}

export const themeScript = `(function(){try{var t=localStorage.getItem("${themeStorageKey}");var d=t==="dark"||(t!=="light"&&matchMedia("${darkQuery}").matches);var r=document.documentElement;r.classList.toggle("dark",d);r.style.colorScheme=d?"dark":"light"}catch(e){}})()`;
