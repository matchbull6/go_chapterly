import "@typespec/http";
import "@typespec/openapi";
import "./common.tsp";
import "./users.tsp";

using Http;
using OpenAPI;

namespace Chapterly;

@extension("additionalProperties", false)
model RegisterRequest {
  @minLength(1)
  @maxLength(100)
  @example("Jane Doe")
  display_name: string;

  @format("email")
  @maxLength(254)
  @example("jane@example.com")
  email: string;

  @doc("8 to 128 characters, any Unicode except control characters (`invalid`); compared after NFC normalization")
  @minLength(8)
  @maxLength(128)
  @example("secret123")
  password: string;
}

@extension("additionalProperties", false)
model LoginRequest {
  @doc("Email or username")
  @minLength(1)
  @maxLength(254)
  @example("jane@example.com")
  login: string;

  @minLength(1)
  @maxLength(128)
  @example("secret123")
  password: string;
}

@extension("additionalProperties", false)
model AuthResponse {
  user: User;
}

alias AuthCookies = {
  @doc("Auth cookies: `session` (HttpOnly, SameSite=Lax) and `has_session` (readable by scripts, tells clients a session may exist); both live as long as the session")
  @header("Set-Cookie")
  setCookie: string;
};

@doc("User created, auth cookies set")
model RegisterOk {
  @statusCode _: 201;
  ...AuthCookies;
  @body body: AuthResponse;
}

@doc("Logged in, auth cookies set")
model LoginOk {
  @statusCode _: 200;
  ...AuthCookies;
  @body body: AuthResponse;
}

@doc("Logged out, auth cookies cleared")
model LogoutOk {
  @statusCode _: 204;
  ...AuthCookies;
}

@route("/auth")
@tag("auth")
namespace Auth {
  @summary("Register and log in")
  @post
  @route("/register")
  @useAuth(NoAuth)
  @operationId("register")
  op register(@body body: RegisterRequest):
    | RegisterOk
    | BadRequest
    | Conflict
    | UnsupportedMediaType
    | ValidationError
    | RateLimited
    | InternalError;

  @summary("Log in by email or username")
  @post
  @route("/login")
  @useAuth(NoAuth)
  @operationId("login")
  op login(@body body: LoginRequest):
    | LoginOk
    | BadRequest
    | Unauthorized
    | Forbidden
    | UnsupportedMediaType
    | ValidationError
    | RateLimited
    | InternalError;

  @summary("Log out of the current session")
  @doc("""
    Deletes the session of the bearer token or the `session` cookie and clears the auth cookies.
    Cookies are cleared even on 500, when the session may still exist on the server.
    A request without a token returns 204 without touching any session, so 204 alone
    does not confirm server-side revocation.
    """)
  @post
  @route("/logout")
  @useAuth(sessionCookie | bearerAuth | NoAuth)
  @operationId("logout")
  op logout(): LogoutOk | InternalError;
}
