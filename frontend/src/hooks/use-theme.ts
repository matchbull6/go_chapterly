"use client";

import { useSyncExternalStore } from "react";

import {
  applyTheme,
  readTheme,
  type Theme,
  themeStorageKey,
} from "@/lib/theme";

const listeners = new Set<() => void>();

let current: Theme | null = null;

export function getTheme(): Theme {
  current ??= readTheme();
  return current;
}

function notify() {
  listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  const onStorage = (event: StorageEvent) => {
    if (event.key !== themeStorageKey) return;
    current = readTheme();
    listener();
  };
  window.addEventListener("storage", onStorage);
  return () => {
    listeners.delete(listener);
    window.removeEventListener("storage", onStorage);
  };
}

function getServerSnapshot(): Theme {
  return "system";
}

function withoutTransitions(fn: () => void) {
  const style = document.createElement("style");
  style.textContent = "*,*::before,*::after{transition:none!important}";
  document.head.appendChild(style);
  fn();
  void window.getComputedStyle(document.body).opacity;
  requestAnimationFrame(() => style.remove());
}

export function setTheme(theme: Theme) {
  current = theme;
  try {
    localStorage.setItem(themeStorageKey, theme);
  } catch {}
  withoutTransitions(() => applyTheme(theme));
  notify();
}

export function useTheme() {
  const theme = useSyncExternalStore(subscribe, getTheme, getServerSnapshot);
  return { theme, setTheme };
}
