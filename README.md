# cli

`cli gcal` shows today's Google Calendar events in your local time zone. It requests read-only access.

## Install

```sh
go install github.com/jiyeol-lee/cli/cmd/cli@latest
```

To build a checkout:

```sh
go build ./cmd/cli
```

## Commands

```text
cli gcal list [--text] [--join separator]
cli gcal soon [--text] [--join separator]
cli gcal in-progress [--text] [--join separator]
```

Calendar commands emit JSON arrays by default. Empty JSON output is `[]`. `--text` prints one event per line as `Summary (08:30 - 09:00)` for timed events and only the summary for all-day events. Text output always ends with a newline, and an empty result is `N/A`. `--join separator` replaces the newline between text events with the given separator and requires `--text`. The separator may be empty.

`cli gcal in-progress` returns every timed event where the start is at or before the current time and the end is after it. `cli gcal soon` returns every timed event tied for the earliest start after the current time. Both commands preserve calendar order and exclude all-day events.

## Google Calendar setup

Set `XDG_DATA_HOME` to an absolute path. The CLI stores the Google OAuth token at `$XDG_DATA_HOME/cli/google/oauth-token.json` with mode `0600` in a directory with mode `0700`.

Create an OAuth 2.0 client for a desktop application in Google Cloud, enable the Google Calendar API, and configure the client to allow and use this redirect URL:

```text
http://localhost:8000/callback
```

Then export the credentials:

```sh
export GOOGLE_CLIENT_ID=...
export GOOGLE_CLIENT_SECRET=...
```

The first calendar command prints an authorization URL and tries to open it in the system browser. A short-lived loopback server receives the callback. Port 8000 on localhost must be available during the first authorization and any reauthorization. Later runs load and refresh the saved token. The read-only calendar scope is the only requested scope. Set `GCAL_CALENDAR_ID` to override the default `primary` calendar.
