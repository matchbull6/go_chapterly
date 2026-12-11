import "@typespec/http";
import "@typespec/openapi";
import "./common.tsp";
import "./genres.tsp";

using Http;
using OpenAPI;

namespace Chapterly;

enum BookFormat {
  ebook,
  audiobook,
}

enum BookForm {
  novel,
  novella,
  story,
  story_collection,
  poetry_collection,
}

enum BookStatus {
  in_progress,
  completed,
  paused,
}

enum BookSort {
  updated_at,
  published_at,
}

@extension("additionalProperties", false)
model UserShort {
  @format("uuid") id: string;
  @example("jane_austen") username: string;
  @example("Jane Austen") display_name: string;
  avatar: string | null;
}

@extension("additionalProperties", false)
model BookListItem {
  @format("uuid") id: string;

  @doc("Short number for URLs: `/books/686849`")
  @example(686849)
  public_id: int64;

  @example("Pride and Prejudice") title: string;
  cover: string | null;

  @doc("In `position` order")
  authors: UserShort[];

  genres: Genre[];

  @doc("ISO 639-1 code of the book text")
  @example("en")
  language: string;

  format: BookFormat;
  form: BookForm;
  status: BookStatus;
  is_exclusive: boolean;
  is_18_plus: boolean;
  is_ai_generated: boolean;

  @doc("In minor units (kopecks, cents); `null` for free books")
  price: int32 | null;

  @doc("First publication")
  published_at: utcDateTime;

  updated_at: utcDateTime;
}

enum DownloadAccess {
  all,
  none,
}

@extension("additionalProperties", false)
model Book {
  ...BookListItem;
  description: string;
  tags: string[];

  @doc("ISO 639-1 code of the original for translations, otherwise `null`")
  original_language: string | null;

  download_access: DownloadAccess;
}

@doc("Published book")
model GetBookOk {
  @statusCode _: 200;
  @body body: Book;
}

@extension("additionalProperties", false)
model BookList {
  items: BookListItem[];
  pagination: Pagination;
}

@doc("Page of published books")
model ListBooksOk {
  @statusCode _: 200;
  @body body: BookList;
}

@route("/books")
@tag("books")
namespace Books {
  @summary("Catalog of published books")
  @get
  @useAuth(NoAuth)
  @operationId("listBooks")
  op listBooks(
    ...PageQuery,

    @doc("Newest first: `updated_at` — recently updated, `published_at` — recently published")
    @query
    sort?: BookSort = BookSort.updated_at,

    @doc("Language of genre names")
    @query
    locale?: Locale = Locale.en,
  ): ListBooksOk | ValidationError | Forbidden | InternalError;

  @summary("Published book")
  @get
  @route("/{id}")
  @useAuth(NoAuth)
  @operationId("getBook")
  op getBook(
    @doc("`public_id` or UUID. Clients redirect UUID addresses to `/books/{public_id}`")
    @path
    id: string,

    @doc("Language of genre names")
    @query
    locale?: Locale = Locale.en,
  ): GetBookOk | ValidationError | Forbidden | NotFound | InternalError;
}
