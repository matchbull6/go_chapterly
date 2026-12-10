import "@typespec/http";
import "@typespec/openapi";
import "@typespec/openapi3";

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

@extension("additionalProperties", false)
model User {
  @format("uuid") id: string;
  @example("id123456789") username: string;
  @example("Jane Doe") display_name: string;
  @format("email") email: string;
  avatar: string | null;
  bio: string;
  role: Role;
  created_at: utcDateTime;
}

enum Locale {
  ru,
  en,
}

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

enum Role {
  user,
  moderator,
  admin,
}

@extension("additionalProperties", false)
model Error {
  code: ErrorCode;

  @doc("English text for logs and debugging; clients show a translation of `code`")
  message: string;

  @doc("""
    Only for VALIDATION_ERROR. Keys are request field names, one error per field.
    Clients translate `code` and substitute `params`.
    """)
  fields?: Record<FieldError>;
}

@extension("additionalProperties", false)
model FieldError {
  code: FieldErrorCode;
  params?: FieldErrorParams;
}

@doc("""
  - `required`: missing or blank
  - `invalid_email`: not a valid email address
  - `too_short` / `too_long`: length is below `params.min` / above `params.max`; for strings in characters, for arrays in items
  - `too_small` / `too_large`: number is below `params.min` / above `params.max`
  - `not_allowed`: value is not one of `params.allowed`
  - `invalid`: any other rule
  """)
enum FieldErrorCode {
  required,
  invalid_email,
  too_short,
  too_long,
  too_small,
  too_large,
  not_allowed,
  invalid,
}

@extension("additionalProperties", false)
model FieldErrorParams {
  min?: integer;
  max?: integer;
  allowed?: string[];
}

enum ErrorCode {
  BAD_REQUEST,
  UNSUPPORTED_MEDIA_TYPE,
  VALIDATION_ERROR,
  UNAUTHORIZED,
  INVALID_CREDENTIALS,
  FORBIDDEN,
  USER_BANNED,
  PURCHASE_REQUIRED,
  NOT_FOUND,
  CONFLICT,
  RATE_LIMITED,
  INTERNAL_ERROR,
}

alias AuthCookies = {
  @doc("`access_token` and `refresh_token` cookies (HttpOnly, SameSite=Lax)")
  @header("Set-Cookie")
  setCookie: string;
};

@error
@doc("Malformed JSON or unknown field")
model BadRequest {
  @statusCode _: 400;
  @body body: Error;
}

@error
@doc("Not authenticated, invalid credentials or invalid session")
model Unauthorized {
  @statusCode _: 401;
  @body body: Error;
}

@error
@doc("User is banned")
model Forbidden {
  @statusCode _: 403;
  @body body: Error;
}

@error
@doc("Email is taken")
model Conflict {
  @statusCode _: 409;
  @body body: Error;
}

@error
@doc("Content-Type is not application/json")
model UnsupportedMediaType {
  @statusCode _: 415;
  @body body: Error;
}

@error
@doc("Request failed validation")
model ValidationError {
  @statusCode _: 422;
  @body body: Error;
}

@error
@doc("Too many requests")
model RateLimited {
  @statusCode _: 429;

  @doc("Seconds to wait before retrying")
  @header("Retry-After")
  @minValue(1)
  retryAfter: integer;

  @body body: Error;
}

@error
@doc("Unexpected server error")
model InternalError {
  @statusCode _: 500;
  @body body: Error;
}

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

@doc("Current user")
model GetMeOk {
  @statusCode _: 200;
  @body body: User;
}

@doc("All genres")
model ListGenresOk {
  @statusCode _: 200;
  @body body: Genre[];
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
    On 401 and 403 both auth cookies are cleared.
    """)
  @post
  @route("/refresh")
  @useAuth(refreshCookie)
  @operationId("refresh")
  op refresh(): RefreshOk | Unauthorized | Forbidden | InternalError;

  @summary("Log out of the current session")
  @doc("""
    Deletes the session of the `refresh_token` cookie and clears both auth cookies.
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

@route("/users")
@tag("users")
namespace Users {
  @summary("Current user")
  @get
  @route("/me")
  @operationId("getMe")
  op getMe(): GetMeOk | Unauthorized | InternalError;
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
  ): ListGenresOk | ValidationError | InternalError;
}
