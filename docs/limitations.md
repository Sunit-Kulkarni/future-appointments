# Limitations

What this service does not do yet, and the constraints of the tools it uses.

## Auth is a stub

There is no identity provider. Each developer signs tokens with a local key, and the token's subject is a `users.id`. [Security](security.md#replacing-the-stub-with-an-identity-provider) lists the steps to switch to a real provider.

Any signed-in user can list any trainer's appointments; there are no per-record permissions.

## Not deployed to a cloud

The images run self-hosted against local Postgres ([Deployment](deployment.md)). There is no cloud deployment, infrastructure code or deploy pipeline.

## Atlas runs logged out

Schema changes use Atlas without an account. Logged out, Atlas ignores views, functions, triggers and extensions, so the schema uses none. See [Database](database.md).

## Encore v2 is new

The service uses Encore's v2 SDK, version 2.0.6. Constraints found so far:

- `encore policy check` doesn't build the app, so code that fails to compile can pass it. CI runs `encore check` as well.
- The self-hosted infra config must be JSON.
- Self-hosted images are about 900 MB each, because Encore's default base image ships Node.js, Python and Bun. A slimmer base image is untested.

## Not built

- Pagination on the appointment list.
- Cancelling an appointment.
- One-off availability changes, such as holidays.
- Idempotency keys on bookings.
- Notifications when an appointment is booked.
- Appointments of other lengths (see [Architecture](architecture.md#if-appointment-lengths-vary)).
