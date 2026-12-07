"use client";

import { useLayoutEffect } from "react";

import { getTheme, useTheme } from "@/hooks/use-theme";
import { applyTheme, systemDarkQuery } from "@/lib/theme";

export function ThemeSync() {
  const { theme } = useTheme();

  useLayoutEffect(() => {
    const sync = () => applyTheme(getTheme());
    sync();
    const query = systemDarkQuery();
    query.addEventListener("change", sync);
    return () => query.removeEventListener("change", sync);
  }, [theme]);

  return null;
}
