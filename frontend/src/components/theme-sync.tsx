"use client";

import { useLayoutEffect } from "react";

import { useTheme } from "@/hooks/use-theme";
import { applyTheme, systemDarkQuery } from "@/lib/theme";

export function ThemeSync() {
  const { theme } = useTheme();

  useLayoutEffect(() => {
    applyTheme(theme);
    if (theme !== "system") return;
    const query = systemDarkQuery();
    const onChange = () => applyTheme("system");
    query.addEventListener("change", onChange);
    return () => query.removeEventListener("change", onChange);
  }, [theme]);

  return null;
}
