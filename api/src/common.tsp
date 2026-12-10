import "@typespec/http";
import "@typespec/openapi";

using Http;
using OpenAPI;

namespace Chapterly;

model accessCookie is ApiKeyAuth<ApiKeyLocation.cookie, "access_token">;
model refreshCookie is ApiKeyAuth<ApiKeyLocation.cookie, "refresh_token">;
@extension("bearerFormat", "JWT")
model bearerAuth {
  type: AuthType.http;
  scheme: "bearer";
}

enum Locale {
  ru,
  en,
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
@doc("Not found")
model NotFound {
  @statusCode _: 404;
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

model PageQuery {
  @doc("Page number, starting from 1")
  @query
  @minValue(1)
  @maxValue(1000000)
  page?: int32 = 1;

  @doc("Items per page")
  @query
  @minValue(1)
  @maxValue(100)
  limit?: int32 = 20;
}

@extension("additionalProperties", false)
model Pagination {
  @example(1) page: int32;
  @example(20) limit: int32;
  @example(109) total: int64;

  @doc("Total number of pages, 0 when the list is empty")
  @example(6)
  pages: int64;
}
