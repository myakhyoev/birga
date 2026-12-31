# Architecture

The API is a single Go binary (`cmd/server`) built with
[gin](https://github.com/gin-gonic/gin) for HTTP and [pgx](https://github.com/jackc/pgx)
for PostgreSQL. It follows a layered "clean architecture" layout: business rules in the
middle, transport and storage at the edges.

## Layers

```
            HTTP request
                 │
   ┌─────────────▼──────────────┐
   │ gateways/rest              │  routing, auth, parsing, response envelope
   └─────────────┬──────────────┘
                 │ small interfaces declared by the gateway
   ┌─────────────▼──────────────┐
   │ usecases/<action>          │  one package per business action, validation
   └──────┬───────────────┬─────┘
          │               │ interfaces declared by each use case
   ┌──────▼──────────────┐   ┌─────▼──────┐
   │ dbstore, redisstore │   │ drivers    │  storage / external services
   └──────┬──────────────┘   └─────┬──────┘
          ▼                        ▼
   PostgreSQL, Redis          Play Mobile (SMS), AWS S3, ...

   domain/  plain types shared by every layer (no dependencies)
   errs/    application errors, mapped to HTTP codes by the gateway
```

Dependencies point inward. A use case declares the interface it needs (for example
`activityRepo` with a single `Create` method) and `dbstore` satisfies it implicitly. The REST
server likewise depends on interfaces, not on use case structs. This keeps every layer unit
testable with small fakes.

## Directory map

| Path | Purpose |
|---|---|
| `cmd/server/` | entrypoint: reads env config, handles SIGINT/SIGTERM, top-level swagger annotations; `birga_backend seed-photos <dir>` runs the seed photo step instead of the API |
| `cmd/figma-content/` | developer tool: turns new activities, tips and short reads of the Figma page "Content" into a migration, see [figma-content.md](figma-content.md) |
| `internal/config/` | `config.Application`, loaded from environment variables ([setup.md](setup.md#configuration)) |
| `internal/bootstrap/` | wires everything: logger, DB pool, `dbstore`, drivers, use cases, REST server; runs teardown on shutdown |
| `internal/domain/` | business types (`Activity`, `ActivityFilter`, `ActivityUpdate`, `Completion`, `CompletionFilter`, `Streak`, `StreakDay`, `Plan`, `PlanItem`, `PlanDay`, `PlanPick`, `User`, `UserUpdate`, `UserFilter`, `OTPPurpose`, `OTPSendRequest`, `OTPVerifyRequest`, `OTPLimits`, `OTPVerifyOutcome`, `Media`, `MediaUpload`, `SignUpRequest`, `TokenPair`, `AccessToken`, `UserAuth`, `UserRole`, `TokenClaims`, `Principal`, `Child`, `Goal`, `GoalUpdate`, `Article`, `ArticleUpdate`, `ArticleFilter`, `DailyArticle`, `DailyArticles`, `Post`, `PostUpdate`, `PostFilter`, `DailyPost`, `DailyPosts`), constants and format checks (relationships, goal names, age range, username, phone, Uzbek phone, OTP code), OTP and token hashing, the local day (`Location`, `LocalDay`) and the streak calculation (`ComputeStreak`, `StreakDays`), the plan rules (`PlanGoals`, `BuildPlanDays`), and `NormalizeIDs` for lists of goal ids |
| `internal/errs/` | `errs.Error` type and sentinel errors (`list.go`) |
| `internal/dbstore/` | PostgreSQL repositories (`User()`, `Auth()` for `user_auth`, `Child()` for `children` and `user_children`, `Activity()`, `Completion()` for `activity_completions`, `Plan()` for `child_plans` and `child_plan_days`, `Media()`, `Goal()` for `goals`, `Article()` for `articles`, `article_reads` and `user_daily_articles`, `Post()` for `posts` and `user_daily_posts`, `Topic()` for `topics`, `Tip()` for `tips` and `user_daily_tips`, `Extra()` for `child_day_extras`, `Milestone()` for `milestones` and `child_milestones`; `daily.go` holds the daily pick they share) and the transaction helper |
| `internal/tokens/` | issues and parses the HS256 JWTs (`tokens.Issuer`): access and refresh tokens, `JWT_*` config |
| `internal/redisstore/` | Redis state: one-time codes, the "phone verified" marks and the send-OTP rate limiter (`store.OTP()`) |
| `internal/drivers/` | clients for external services, one package each (`playmobile`; `smslog` is the fake SMS sender; `s3storage` for files) |
| `internal/usecases/` | `activity_creator`, `activity_getter`, `activity_lister`, `activity_updater`, `activity_deleter`, `completion_recorder`, `completion_lister`, `streak_getter`, `child_creator`, `child_getter`, `child_lister`, `child_updater`, `plan_getter`, `goal_creator`, `goal_getter`, `goal_lister`, `goal_updater`, `goal_deleter`, `token_checker`, `user_creator`, `user_getter`, `user_lister`, `user_updater`, `user_deleter`, `otp_sender`, `otp_verifier`, `media_uploader`, `user_signup`, `user_login`, `user_logout`, `token_refresher`, `profile_updater`, `password_resetter`, `article_creator`, `article_getter`, `article_lister`, `article_updater`, `article_deleter`, `article_reader`, `daily_article`, `post_creator`, `post_getter`, `post_lister`, `post_updater`, `post_deleter`, `daily_post`, `topic_manager`, `tip_manager`, `daily_tip`, `pro_plan`, `today_list`, `milestone_manager`, `child_milestones`, `photo_seeder`, `media_variants` (the photo size worker). The newer packages group the admin actions of one entity (create, get, list, update, delete) as methods of one use case instead of one package per action |
| `internal/gateways/rest/` | gin server, middleware, routes, handlers with swagger comments, response envelope |
| `pkg/logger/` | zap wrapper carrying request-scoped fields through `context.Context`; `ginlog` (request id, access log, recovery), `httplog` (outgoing call logging) |
| `pkg/metrics/` | Prometheus collectors for HTTP server, HTTP client, pgx queries and pool; `/metrics` server |
| `pkg/remote/` | JSON-over-HTTP client used by drivers; non-2xx responses become `*remote.StatusError` |
| `pkg/imagevariant/` | photo resizing: decodes JPEG/PNG/WebP (turns phone JPEGs upright from their EXIF orientation), cuts a frame, scales with Catmull-Rom (`golang.org/x/image/draw`), encodes JPEG q85 |
| `api/docs/` | generated swagger (`make swag-init`); never edit by hand |
| `migrations/` | golang-migrate SQL files ([data-model.md](data-model.md)) |
| `seeds/` | optional starter data, loaded by hand (`make seed`), never by migrations |

`pkg/` holds project-independent code written for Birga. Birga does not depend on any
company-internal libraries.

## Startup and shutdown

`bootstrap.New` builds the app in this order, registering a teardown function for each
resource that needs closing:

1. Logger (`pkg/logger`), JSON on stdout, installed as zap's global logger.
2. PostgreSQL pool (`pgxpool`) with the metrics tracer; the process exits if the database
   cannot be pinged within `POSTGRES_CONNECT_TIMEOUT`.
3. `dbstore.New(pool)`, then the Redis client (`REDIS_URL`); the process exits if Redis cannot
   be pinged within `REDIS_CONNECT_TIMEOUT`. `redisstore.New(rdb)`.
4. Drivers: the SMS sender chosen by `SMS_PROVIDER` (`playmobile` or `log`). Startup fails on
   an unknown provider, on `playmobile` without credentials, and on `log` in production.
5. Use cases, with `tokens.Issuer`; startup fails if `JWT_SECRET` is shorter than 32 bytes.
6. REST server.

`App.Run` starts the metrics server on `METRICS_PORT`, the background jobs (the
[photo variant worker](#photo-variants), when S3 is configured) and the API on `HTTP_PORT`, then waits
for a signal or a server error. The background jobs are stopped and awaited first. Teardown runs in reverse order: the HTTP server gets 10 seconds
to finish in-flight requests, then the Redis client and the DB pool close, then the logger
flushes. `/health` pings both PostgreSQL and Redis (`bootstrap.healthCheck`).

`birga_backend seed-photos <dir>` (a deploy step, see [operations.md, "Seed photos"](operations.md#seed-photos))
does not start the API: `bootstrap.SeedPhotos` builds only the logger, the S3 client, the
database pool and `media_uploader`, runs `photo_seeder` over `<dir>/sources.tsv` and exits. It
needs no Redis, and does nothing when S3 is not configured.

## Request flow

Middleware order on every request (`gateways/rest/server.go`):

1. `ginlog.RequestID` reads `X-Request-Id` or generates one, stores it in the context and
   echoes it in the response.
2. `ginlog.Recovery` turns panics into a 500 with the JSON error envelope and logs the stack.
3. `ginlog.LogExcept` writes one access log line per request (skips `/ping`, `/health`,
   `/swagger/*`), including the JSON response body (`response`, at most 16 KiB).
4. `metrics.Gin` records duration and in-flight counters, labelled with the application
   error code.
5. CORS: allows any origin, answers `OPTIONS` with 204.

Unknown routes (`NoRoute`, 404) and wrong methods (`NoMethod`, 405) also answer with the
envelope, so every error a client sees has `error_code` and `error_note`.

`/v1/admin/*` additionally runs `adminAuth` (see [api.md](api.md#admin-authentication)).

A handler parses input, calls one use case, and passes the result to `rest.Return`, which
writes the response envelope.

`rest.New` takes the activity creator, lister and getter as their own arguments; the activity
updater and deleter come grouped in `rest.ActivityEditUseCases`, the per-child ones in
`rest.ChildActivityUseCases` (child creator, getter, updater, plan, completion recorder and lister, streak), the user
use cases in `rest.UserUseCases` (creator, lister, getter, updater, deleter), the OTP ones in
`rest.OTPUseCases` (sender, verifier) and the auth ones in `rest.AuthUseCases` (sign-up,
refresher, access token checker, login, logout, forgot password). Group the use cases of
new resources the same way rather than growing the argument list.

`child_creator` takes the plan getter as its `planStarter` and calls `Start` inside its own
transaction, so a new child and its first plan are written together; `completion_recorder`
marks the plan day in the same transaction as the completion (`planRepo.MarkDone`).

## Errors

All errors that should reach a client are `*errs.Error` values that wrap a sentinel from
`internal/errs/list.go` (`ErrValidation`, `ErrBadRequest`, `ErrNotFound`, ...).

- Create one with `errs.Errf(errs.ErrValidation, "unknown goal %q", goal)`; it still matches
  `errors.Is(err, errs.ErrValidation)` but carries a specific message.
- `errs.Wrap(err)` classifies any unknown error (driver, SQL) as `ErrInternal`.
- `rest.Return` maps the sentinel to an HTTP status and `error_code`. For internal errors it
  returns only `"internal error"` to the client; the real message goes to the access log.

The full mapping table is in [api.md](api.md#errors).

## Database access

- Repositories hang off `DBStore` (`store.Activity()`, `store.User()`, `store.Auth()`, `store.Media()`, `store.Child()`, `store.Completion()`).
- `DBStore.InTx(ctx, fn)` runs `fn` in a read-committed transaction. Repository calls made
  with the `ctx` that `fn` receives join the transaction automatically
  (`sqlClientByCtx` picks the `pgx.Tx` from the context, or the pool otherwise).
- Queries use positional parameters only; dynamic filters and partial updates build the
  `WHERE` / `SET` clause from fixed fragments (`activityWhere`, `activitySet`, `userSet`, `childFrom`, `childSet`), so values never
  enter the SQL text.
- Soft-deletable tables (`users`, `children`, `activities`) are filtered with `deleted_at IS NULL` in every
  repository query, and delete is an `UPDATE ... SET deleted_at = NOW()`.
- A unique-index violation (`23505`) is mapped to a specific `errs.ErrConflict` error by
  constraint name (`userConflict`), which the gateway turns into a 409. A failed `CHECK`
  (`23514`) on `children` becomes `errs.ErrValidation`.
- Many-to-many links (`user_children`) are plain rows with a composite primary key and no
  `deleted_at`. `childRepo.AddParent` checks that both sides are active in the same statement
  and ignores an existing link (`ON CONFLICT DO NOTHING`); reads join through active rows
  only, so a soft-deleted user or child disappears from the other side without touching the
  links.
- Rows scan into `db*` structs with `db:"..."` tags and convert to domain types with
  `toDomain()`.

## Redis

`internal/redisstore` holds state that expires: one-time codes and rate-limit counters (key
layout in [data-model.md](data-model.md#redis-keys)). It uses
[go-redis](https://github.com/redis/go-redis) v9.

- Logic that must not race runs as a Lua script (`redis.NewScript`), which Redis executes
  atomically: `acquireScript` checks the cooldown and both hourly counters and only then counts
  the send; `verifyScript` compares the hash and on a match deletes the code and sets the
  `verified` mark, or counts the attempt and deletes the code after the last one. Several API instances can share one Redis.
- Scripts return small integer tuples; the Go side maps them to `errs` values
  (`ErrRateLimited` with the wait in seconds) or `domain.OTPVerifyOutcome`.
- Use cases declare the methods they need (`otpStore`), exactly as with `dbstore`.

## Authentication

Phone verification is handed over through Redis rather than a token; sign-up skips it for now:

1. `otp_verifier` runs `verifyScript` (or, for `OTP_DEFAULT_CODE`, `otpRepo.MarkVerified`, which
   drops any pending code and sets the same mark); a match sets `birga:otp:verified:<purpose>:<phone>` for
   `OTP_VERIFIED_TTL`. Profile phone changes and password resets read it (step 6).
2. `user_signup` does not use OTP: it validates the fields (including `relationship`; goals are
   not part of sign-up, they belong to each child), hashes the password with bcrypt
   (default cost 10), and in one `InTx` creates the `users` row (no photo; relationship set),
   issues the token pair
   with role `unverified_user` and inserts `user_auth` with that role and the SHA-256 hashes of
   both tokens.
3. `token_refresher` parses the refresh token (`tokens.Issuer.Parse`: HS256 only, issuer,
   expiry when the token has one, `typ`; refresh tokens carry no `exp` while `JWT_REFRESH_TTL`
   is 0, access tokens must have one), loads `user_auth` and compares hashes in constant time, then issues a new
   access token with the role currently in `user_auth` and stores its hash. A soft-deleted user has no `user_auth` row, so their
   refresh token stops working at once.
4. Signed-in routes use the `userAuth` middleware (`gateways/rest/middleware.go`). It reads
   `Authorization: Bearer <token>` and calls `token_checker`, which parses the token as an
   access token, loads `user_auth` and compares the stored access token hash in constant time.
   So only the latest access token works, and a deleted user's token stops working at once.
   `token_checker` returns a `domain.Principal` (user id and the role stored in `user_auth`
   now, not the token's claim). `userAuth(roles...)` takes an optional role list and answers
   403 (`errs.ErrRoleNotAllowed`) for any other role. The middleware stores the user id and
   role in the gin context; handlers read the id with `currentUserID(c)` and pass it to the
   use case. `adminAuth` uses `userAuth(domain.UserRoleAdmin)` when an `Authorization` header
   is present and falls back to the `X-Admin-Key` check otherwise.
5. Authorization is per resource, in the use case: per-child use cases call
   `childRepo.GetForParent(childID, userID)` first, which answers `ErrChildNotFound` for a
   child the user is not linked to. `/v1/me...` handlers only ever pass `currentUserID(c)`, so
   a user can only read or change their own account.
6. Account changes reuse the verified mark: `profile_updater` wraps `user_getter` and
   `user_updater` and, for a new phone number, requires the `update_user` mark for that
   number; `password_resetter` requires the `reset_password` mark for the user's stored
   number, then writes the bcrypt hash and a new token pair in one `authRepo.SetCredentials`
   call, which signs out every other device. Both delete the mark only after the write.
   `DELETE /v1/me` reuses `user_deleter`; the soft-delete triggers remove `user_auth` and
   orphaned children.
7. Signing in and out: `user_login` loads `user_auth` by username (`authRepo.GetByUsername`),
   compares the bcrypt hash (or a dummy hash for an unknown username, so timing does not reveal
   it), issues a new pair and stores both hashes with `authRepo.SetTokens`, which signs out
   any other device. `user_logout` calls `SetTokens` with empty hashes (stored as `NULL`), so
   `token_checker` and `token_refresher` reject the old tokens. Forgot password is
   `password_resetter.ExecuteByPhone`: it finds the active user by phone (`userRepo.GetByPhone`)
   and then runs the same steps as `PUT /v1/me/password`.

## Drivers

A driver wraps one external service using `pkg/remote`, with `pkg/metrics.RoundTripper` and
`pkg/logger/httplog` in the transport so every outgoing call is timed and logged. It maps
provider failures to `errs` values (4xx to `ErrBadRequest`, transport failures to
`ErrConnection`).

SMS drivers implement `Send(ctx, messageID, phone, text) error`; the use case passes its own
message id (a fresh UUID per send).

- `internal/drivers/playmobile` calls Play Mobile (smsxabar.uz): `POST
  <PLAYMOBILE_BASE_URL>/broker-api/send` with HTTP Basic auth and
  `{"messages": [{"recipient": "998901234567", "message-id": "<id>", "sms": {"originator":
  "<PLAYMOBILE_ORIGINATOR>", "content": {"text": "..."}}}]}`. Any 2xx means accepted (the body
  is plain text). A 400 carries `{"error-code", "error-description"}` (for example 102 account
  locked, 401 empty originator); since input is validated first, 4xx is treated as our
  misconfiguration (`ErrInternal`), 5xx and network errors as `ErrConnection`. Delivery
  reports (webhook) are not handled yet.
- `internal/drivers/smslog` logs the message instead of sending it, for local development.

- `internal/drivers/s3storage` stores files in S3 with the AWS SDK for Go v2 (the SDK, not
  `pkg/remote`, because S3 needs SigV4 signing). Its HTTP client still goes through
  `metrics.RoundTripper` (service `s3`). It offers `Put`, `Delete`, `URL(key)` and `Presign(key, ttl)` (a signed GET link,
  computed locally without calling S3); failures
  become `ErrConnection`. Objects are written with `Cache-Control: public, max-age=31536000,
  immutable`, since a key is never reused. `S3_ENDPOINT` points it at MinIO or LocalStack.
  With `S3_BUCKET` empty, bootstrap builds no S3 client and no `media_uploader`, and the REST
  server answers `POST /v1/media` and `GET /v1/media/{id}` with 503. The bucket is private:
  `media_uploader.Link` looks up the media row and presigns its key, and `GET /v1/media/{id}`
  redirects to that link (`?size=` picks a variant key instead, see below). Views with a photo carry
  `photo_url` = `/v1/media/{photo_id}` and `photo_main_url`/`photo_thumb_url`/`photo_small_url`.

### Photo variants

Uploads keep the original and the sizes (variants) are made in the background, inside the API
process, so no AWS Lambda or extra server is needed:

1. `media_uploader.Execute` stores the original under `media/<id>.<ext>` and inserts the media row
   with its `kind` (`profile` or `content`) and optional crop; an image with a kind gets
   `variants_status = 'pending'`. It then calls `OnUpload`, which wakes the worker.
2. `media_variants.Run` (started by `App.Run`) loops: it claims the oldest pending row
   (`mediaRepo.ClaimPending`: `UPDATE ... WHERE id = (SELECT ... FOR UPDATE SKIP LOCKED)`, counting
   the attempt and stamping `variants_claimed_at`, so two API instances never take the same row),
   downloads the original (`s3storage.Get`), and with `pkg/imagevariant` cuts the kind's frame (the
   chosen crop, or the centre) and renders every size of the kind (`domain.MediaVariantSpecs`:
   profile 800x800 + 250x250; content 1200x600 + 400x200 + a 240x240 centre square of the frame).
   Each is written as `media/<id>/<size>.jpg` and the keys are saved in `media.variants` with status
   `done`. When the queue is empty it sleeps until the next upload or `MEDIA_VARIANTS_INTERVAL`
   (default 1 minute).
3. Failures: an image that cannot be decoded (or over 50 megapixels) is `failed` at once; a storage
   error leaves the row pending, and it is taken again once the claim is 5 minutes old, up to 5
   attempts. Clients never wait: `GET /v1/media/{id}?size=` serves the original until the size exists.
4. `POST /v1/admin/media/{id}/recrop` downloads the original and runs it through `Execute` again with
   the new kind and frame, giving a new media id; ids never change their picture, so phones can
   keep photos by id.

The worker also handles the backfill: migration `000029_media_variants` queued every image already in use.

Request and response bodies of outgoing calls are not logged (`httplog` without
`WithBodies`), so OTP codes never reach the logs when Play Mobile is used.

## Adding a feature

1. Migration: `make migrate-create name=create_things_table`, then `make migrate-up`.
2. Domain type in `internal/domain`.
3. Repository in `internal/dbstore`, plus an accessor on `DBStore`.
4. Use case package in `internal/usecases/<action>` with its own repo/driver interfaces and
   tests.
5. Handler with swagger comments in `internal/gateways/rest`, route in `routes.go`.
6. Wire it in `internal/bootstrap/init.go`, then run `make swag-init`.
7. Update the docs: [api.md](api.md) for new endpoints, [data-model.md](data-model.md) for
   new tables, this file for new layers or patterns, [setup.md](setup.md) for new config.
