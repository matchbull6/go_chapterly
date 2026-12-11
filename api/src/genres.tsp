import "@typespec/http";
import "@typespec/openapi";
import "./common.tsp";

using Http;
using OpenAPI;

namespace Chapterly;

@extension("additionalProperties", false)
model Genre {
  @example(4) id: int32;
  @example("dark_fantasy") code: string;

  @doc("In the requested locale; falls back to English, then to `code`")
  @example("Dark fantasy")
  name: string;

  @doc("`null` for top-level groups")
  @example(1)
  parent_id: int32 | null;

  @doc("Order among genres with the same `parent_id`")
  @example(3)
  position: int32;
}

@doc("All genres")
model ListGenresOk {
  @statusCode _: 200;
  @body body: Genre[];
}

@route("/genres")
@tag("genres")
namespace Genres {
  @summary("All genres")
  @doc("""
    Flat list: groups first, then subgenres, each ordered by `position`.
    Clients build the tree by `parent_id`.
    """)
  @get
  @useAuth(NoAuth)
  @operationId("listGenres")
  op listGenres(
    @doc("Language of `name`")
    @query
    locale?: Locale = Locale.en,
  ): ListGenresOk | ValidationError | Forbidden | InternalError;
}
