export const bookSorts = ["updated_at", "published_at"] as const;

export type BookSort = (typeof bookSorts)[number];

export const catalogPageSize = 20;

const maxPage = 1_000_000;

type SearchParams = Record<string, string | string[] | undefined>;

export type CatalogParams = {
  page: number;
  sort: BookSort;
};

export function parseCatalogParams(params: SearchParams): CatalogParams {
  return { page: parsePage(params.page), sort: parseSort(params.sort) };
}

function parsePage(value: SearchParams[string]) {
  if (typeof value !== "string" || !/^\d+$/.test(value)) return 1;
  const page = Number(value);
  return page >= 1 && page <= maxPage ? page : 1;
}

function parseSort(value: SearchParams[string]): BookSort {
  return bookSorts.find((sort) => sort === value) ?? bookSorts[0];
}

export function catalogQuery({ page, sort }: CatalogParams) {
  return {
    ...(sort !== bookSorts[0] && { sort }),
    ...(page > 1 && { page: String(page) }),
  };
}
