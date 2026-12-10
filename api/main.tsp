import "@typespec/http";
import "@typespec/openapi";
import "@typespec/openapi3";
import "./src/common.tsp";
import "./src/auth.tsp";
import "./src/users.tsp";
import "./src/genres.tsp";

using Http;
using OpenAPI;

@service(#{ title: "Chapterly API" })
@info(#{
  version: "0.1.0",
  license: #{ name: "MIT", url: "https://opensource.org/licenses/MIT" },
})
@doc("""
  Book publishing and reading platform.
  
  Authentication uses two httpOnly cookies set by register, login and refresh:
  `access_token` (JWT, 15 minutes, Path=/) and `refresh_token` (30 days, Path=/api/v1/auth).
  For curl and tests the access token is also accepted as `Authorization: Bearer <token>`.
  """)
@server("/api/v1")
@tagMetadata("users", #{ description: "Current user" })
@tagMetadata("genres", #{ description: "Genre dictionary" })
@tagMetadata("auth", #{ description: "Registration, login and sessions" })
@useAuth(accessCookie | bearerAuth)
namespace Chapterly;

model accessCookie is ApiKeyAuth<ApiKeyLocation.cookie, "access_token">;
model refreshCookie is ApiKeyAuth<ApiKeyLocation.cookie, "refresh_token">;
@extension("bearerFormat", "JWT")
model bearerAuth {
  type: AuthType.http;
  scheme: "bearer";
}
