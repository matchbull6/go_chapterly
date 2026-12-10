import { describe, expect, it } from "vitest";

import { catalogQuery, parseCatalogParams } from "./catalog";

describe("parseCatalogParams", () => {
  it.each([
    [{}, { page: 1, sort: "updated_at" }],
    [
      { page: "3", sort: "published_at" },
      { page: 3, sort: "published_at" },
    ],
    [{ page: "0" }, { page: 1, sort: "updated_at" }],
    [{ page: "-2" }, { page: 1, sort: "updated_at" }],
    [{ page: "2.5" }, { page: 1, sort: "updated_at" }],
    [{ page: "abc" }, { page: 1, sort: "updated_at" }],
    [{ page: "1000001" }, { page: 1, sort: "updated_at" }],
    [{ page: ["2", "3"] }, { page: 1, sort: "updated_at" }],
    [{ sort: "likes" }, { page: 1, sort: "updated_at" }],
  ])("%j -> %j", (params, expected) => {
    expect(parseCatalogParams(params)).toEqual(expected);
  });
});

describe("catalogQuery", () => {
  it("omits defaults", () => {
    expect(catalogQuery({ page: 1, sort: "updated_at" })).toEqual({});
  });

  it("keeps non-default values", () => {
    expect(catalogQuery({ page: 2, sort: "published_at" })).toEqual({
      page: "2",
      sort: "published_at",
    });
  });
});
