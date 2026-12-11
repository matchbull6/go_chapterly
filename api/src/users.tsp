import "@typespec/http";
import "@typespec/openapi";
import "./common.tsp";

using Http;
using OpenAPI;

namespace Chapterly;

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

enum Role {
  user,
  moderator,
  admin,
}

@doc("Current user")
model GetMeOk {
  @statusCode _: 200;
  @body body: User;
}

@route("/users")
@tag("users")
namespace Users {
  @summary("Current user")
  @get
  @route("/me")
  @operationId("getMe")
  op getMe(): GetMeOk | Unauthorized | Forbidden | InternalError;
}
