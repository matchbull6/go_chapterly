import { describe, expect, it } from "vitest";

import { excerpt } from "./book";

describe("excerpt", () => {
  it.each([
    ["", 10, ""],
    ["Short text", 10, "Short text"],
    ["  Line one\n\nline two  ", 100, "Line one line two"],
    ["The quick brown fox", 12, "The quick…"],
    ["Supercalifragilistic", 5, "Super…"],
    ["ab📚cd", 3, "ab📚…"],
    ["Книга о море и ветре", 9, "Книга о…"],
  ])("excerpt(%j, %i) = %j", (text, max, expected) => {
    expect(excerpt(text, max)).toBe(expected);
  });
});
