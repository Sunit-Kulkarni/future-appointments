# API

The three endpoints and the health check: parameters, examples, responses and errors.

Requests go through the `edge` gateway. Locally it is at `http://edge.localhost:<app port>`; `encore status` shows the port.

```bash
BASE=http://edge.localhost:4000
TOKEN=$(encore exec go run ./edge/cmd/mint-token --user 1)
```

Every endpoint except `GET /health` needs `Authorization: Bearer <token>` and returns `401 unauthenticated` without a valid one. See [Security](security.md) for tokens.

Times are [RFC 3339](https://www.rfc-editor.org/rfc/rfc3339). Every appointment is 30 minutes and starts on a :00 or :30 boundary. Responses are JSON.

The examples assume freshly seeded data (see [Getting started](getting-started.md)).

## Get free slots

`GET /trainers/{trainerID}/slots`

Lists a trainer's free, future 30-minute slots within a time range.

| Query parameter | Required | Description |
| --- | --- | --- |
| `starts_at` | yes | Start of the range. |
| `ends_at` | yes | End of the range. Must be after `starts_at`, and at most 31 days later. |
| `timezone` | no | IANA zone for the returned times. Defaults to the trainer's zone. |

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "$BASE/trainers/1/slots?starts_at=2027-02-01T16:00:00Z&ends_at=2027-02-01T17:00:00Z"
```

```json
{
  "trainer_id": 1,
  "timezone": "America/Los_Angeles",
  "slots": [
    {
      "starts_at": "2027-02-01T08:00:00-08:00",
      "ends_at": "2027-02-01T08:30:00-08:00"
    },
    {
      "starts_at": "2027-02-01T08:30:00-08:00",
      "ends_at": "2027-02-01T09:00:00-08:00"
    }
  ]
}
```

## Book an appointment

`POST /appointments`

| Body field | Description |
| --- | --- |
| `trainer_id` | Trainer to book. |
| `starts_at` | Start time, in the future. |
| `ends_at` | End time, 30 minutes after `starts_at`. |

The appointment is for the token's user; a `user_id` in the body is ignored. The slot must fall within the trainer's availability. Times in the response are in the trainer's zone.

```bash
curl -X POST -H "Authorization: Bearer $TOKEN" "$BASE/appointments" \
  -d '{"trainer_id":1,"starts_at":"2027-02-01T09:00:00-08:00","ends_at":"2027-02-01T09:30:00-08:00"}'
```

```json
{
  "id": 11,
  "trainer_id": 1,
  "user_id": 1,
  "starts_at": "2027-02-01T09:00:00-08:00",
  "ends_at": "2027-02-01T09:30:00-08:00",
  "timezone": "America/Los_Angeles"
}
```

Booking the same slot again returns `409 already_exists`.

## List appointments

`GET /trainers/{trainerID}/appointments`

Lists a trainer's appointments by start time, in the trainer's zone. An unknown trainer returns an empty list. Any signed-in user can list any trainer's appointments for now; see [Limitations](limitations.md).

```bash
curl -H "Authorization: Bearer $TOKEN" "$BASE/trainers/1/appointments"
```

```json
{
  "appointments": [
    {
      "id": 1,
      "trainer_id": 1,
      "trainer_name": "Alice Johnson",
      "user_id": 1,
      "user_name": "User 1",
      "starts_at": "2019-01-24T09:00:00-08:00",
      "ends_at": "2019-01-24T09:30:00-08:00",
      "timezone": "America/Los_Angeles"
    }
  ]
}
```

The response is shortened to one appointment.

## Health

`GET /health` is public and returns `{"status": "ok"}`.

```bash
curl "$BASE/health"
```

## Errors

Errors have this body:

```json
{
  "code": "invalid_argument",
  "message": "starts_at and ends_at are required",
  "details": null
}
```

| Code | Status | When |
| --- | --- | --- |
| `invalid_argument` | 400 | A parameter or body field is missing, malformed or fails validation. |
| `unauthenticated` | 401 | The token is missing or invalid. |
| `not_found` | 404 | The trainer does not exist, or the token's user does not (booking). |
| `already_exists` | 409 | The slot is already booked. |
| `unavailable` | 503 | The database could not be read or written. |
| `internal` | 500 | Unexpected server error. |
