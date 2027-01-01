<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Demo

Run `./demo.sh` to drop every table, migrate fresh, seed demo data and start the app at http://localhost:8000. Use `./demo.sh --no-start` to only reset and seed the database. The script wipes the database named by `DATABASE_URL`.

### Demo accounts

The password for every account is `Passw0rd-demo`.

| Email | Role |
| --- | --- |
| `admin@example.test` | Platform admin: log in at `/admin/login`. On a new browser the login code is texted; locally it is logged and written to `storage/logs/admin-login-code.txt`. |
| `carla@example.test` | Customer, English, has appointments |
| `amal@example.test` | Customer, Arabic (right-to-left) |
| `giorgos@example.test` | Customer, Greek |
| `uri@example.test` | Unverified account |
| `nikos@example.test` | Owner of Papadakis Plumbing (active, has bookings) |
| `mona@example.test` | Owner of Mona's Barber Studio (active) |
| `costas@example.test` | Owner of Ioannou Electrical (active) |
| `layla@example.test` | Owner of Layla Quick Cuts (active) |
| `yiannis@example.test` | Owner of a pending vendor |
| `sara@example.test` | Owner of a disabled vendor |

## Production settings

Set these in the environment before the app serves real users:

- `APP_ENV=production` and `APP_DEBUG=false`, so errors never show their details.
- `APP_URL` is the public `https://` address. Links in emails and the calendar feed are built from it.
- `SESSION_ENCRYPT=true` and `SESSION_SECURE_COOKIE=true`, and serve the site over HTTPS only, so the session cookie is never sent in the clear.
- A real `MAIL_MAILER`, `QUEUE_CONNECTION` and `SESSION_DRIVER=database`, with the queue worker (`queue:work`) and the scheduler running.
- A real SMS provider (`SMS_SENDER=telnyx` with its key and sender). An admin with a phone is texted a login code on every new browser, and outside local development and tests the login refuses to continue (and logs an error) while only the `log` sender is set up, so no admin could log in.
- Never run `e2e:seed` against it: the command refuses any database that is not meant for the browser tests.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Contributing

We welcome bug reports and feature ideas as [issues](https://github.com/laravel/go/issues). This repository doesn't accept pull requests from outside contributors. Instead, once the Laravel team approves an issue, an agent makes the change and opens the pull request. To learn what makes a good issue and what happens after you open one, check out the [contribution guide](CONTRIBUTING.md).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

Please review [our security policy](https://github.com/laravel/go/security/policy) on how to report security vulnerabilities.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).
