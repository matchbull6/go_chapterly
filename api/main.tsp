import "@typespec/http";
import "@typespec/openapi";
import "@typespec/openapi3";
import "./src/common.tsp";
import "./src/auth.tsp";
import "./src/users.tsp";
import "./src/genres.tsp";
import "./src/books.tsp";

using Http;
using OpenAPI;

@service(#{ title: "Chapterly API" })
@info(#{
  version: "0.1.0",
  license: #{ name: "MIT", url: "https://opensource.org/licenses/MIT" },
})
@doc("""
  Book publishing and reading platform.
  
  Authentication uses an opaque session token stored on the server, set by register and login
  as the httpOnly `session` cookie. The same token is accepted as `Authorization: Bearer <token>`.
  A session lasts 30 days since it was last renewed, but no longer than a year since login.
  A request with the cookie renews it at most once a day and sets the auth cookies again,
  so activity within a day after a renewal does not move the expiry.
  A request with an unknown or expired session cookie is served as anonymous and clears
  the auth cookies. A request with the session of a banned user gets 403 `USER_BANNED`;
  all sessions of the user are deleted and the auth cookies cleared.
  Login and register end the session sent with the request one minute later
  and never renew it, so requests already in flight still pass.
  """)
@server("/api/v1")
@tagMetadata("users", #{ description: "Current user" })
@tagMetadata("genres", #{ description: "Genre dictionary" })
@tagMetadata("books", #{ description: "Book catalog" })
@tagMetadata("auth", #{ description: "Registration, login and sessions" })
@useAuth(sessionCookie | bearerAuth)
namespace Chapterly;
