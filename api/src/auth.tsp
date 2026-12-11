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

@extension("additionalProperties", false)
model RefreshResponse {
  @example(utcDateTime.fromISO("2026-12-05T10:15:00Z"))
  access_expires_at: utcDateTime;
}

alias AuthCookies = {
  @doc("Auth cookies: `access_token` and `refresh_token` (HttpOnly, SameSite=Lax) and `has_session` (readable by scripts, tells clients a session may exist; lives as long as `refresh_token`)")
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

@doc("Tokens rotated, new auth cookies set")
model RefreshOk {
  @statusCode _: 200;
  ...AuthCookies;
  @body body: RefreshResponse;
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

  @summary("Rotate the refresh token and issue a new access token")
  @doc("""
    Exchanges the `refresh_token` cookie for a new pair of tokens; the old refresh token stops working.
    The auth cookies are cleared when the session has expired (401) or the user is banned (403).
    A 401 for a missing, unknown or already rotated token leaves them: another tab may have rotated it.
    """)
  @post
  @route("/refresh")
  @useAuth(refreshCookie)
  @operationId("refresh")
  op refresh(): RefreshOk | Unauthorized | Forbidden | InternalError;

  @summary("Log out of the current session")
  @doc("""
    Deletes the session of the `refresh_token` cookie and clears the auth cookies.
    Cookies are cleared even on 500, when the session may still exist on the server.
    A request without the cookie returns 204 without touching any session, so 204 alone
    does not confirm server-side revocation.
    """)
  @post
  @route("/logout")
  @useAuth(refreshCookie | NoAuth)
  @operationId("logout")
  op logout(): LogoutOk | InternalError;
}
