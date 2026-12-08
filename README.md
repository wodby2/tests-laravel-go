# Laravel Go boilerplate for Wodby

A [Laravel Go](https://laravel.com/go/docs) application with an Inertia, React and TypeScript frontend, ready
to deploy on Kubernetes with [Wodby](https://wodby.com). It is Laravel's own
[`laravel/go`](https://github.com/laravel/go) application skeleton with the few additions Wodby needs.

Deploy it with the [Laravel Go stack](https://wodby.com/stacks/laravel-go), which runs it on the
[Laravel Go service](https://github.com/wodby/service-laravel-go) with PostgreSQL.

## What Wodby adds to the skeleton

- **Hosts and proxies** (`bootstrap/wodby.go`, called from `bootstrap/app.go`). Wodby's ingress terminates HTTPS in front of the application, and an
  environment answers on several hosts: its routes, custom domains and its name inside the environment. When the
  application runs on Wodby, it trusts the private networks the ingress connects from, so generated URLs start with
  `https://`, and it accepts the hosts Wodby lists in `WODBY_HOSTS`. Elsewhere, Laravel's defaults apply.
  `TRUSTED_PROXIES`, a comma-separated list of addresses or networks, replaces the trusted networks.
- **`.wodby/pipeline.yml`**: Wodby CI checks the code with `go vet ./...` and builds the image with the service's
  Dockerfile: `npm ci && npm run build`, then `go build`. The image holds the binary and `public/` and `storage/`.
- **`.wodby/post-deployment.yml`**: after a deployment, checks that `/up` and the welcome page answer.

The service sets the rest through environment variables: the application key, `APP_URL`, the database and Redis
URLs, the listening address and port, and the session, cache and queue stores. Don't commit a `.env` file.

## Deployments

- Migrations run before each new version rolls out (`migrate --force`), while the previous version keeps serving.
  Keep them compatible with the previous version.
- The stack's queue worker runs `queue:work` and its scheduler runs `schedule:work`.
- Tests use PostgreSQL (`RefreshDatabase`), so Wodby CI doesn't run them. Run `go test ./...` where a database is
  available.

## Develop locally

Follow Laravel's [installation guide](https://laravel.com/go/docs/installation): copy `.env.example` to `.env`,
run `key:generate` and `migrate`, then `npm run dev` (air rebuilds the app on changes).

## License

The Laravel Go skeleton is open-sourced software licensed under the [MIT license](LICENSE.md).
