# TalkingBeats frontend

React and TypeScript interface for the Go forum API. Use Node.js 24 or newer for
all commands, including the API-client tests.

## Run locally

Start the backend from the repository root:

```bash
go run cmd/server/main.go
```

In a second terminal:

```bash
cd frontend/talkingBeats
npm install
npm run dev
```

Open the URL printed by Vite. Requests use relative `/api` URLs; the existing
Vite proxy forwards them to `http://localhost:8000`. A production host must also
forward `/api` to the Go service.

## Accounts, topics and posts

- The app checks `/api/auth/me` on startup and restores an existing session.
  Signed-out visitors can open the Sign in and Register forms from the top right
  of the header. Server or network errors offer a retry.
- Registration and login send JSON credentials and use the returned user directly.
  Passwords preserve spaces and case. The browser manages the HttpOnly session
  cookie; credentials and session tokens are not stored in local storage.
- Logout handles the API's empty `204` response and clears account state only
  after success. Failed logout requests can be retried.
- Public topic lists remain available while signed out. Signed-in users can
  select Create a topic above the list to open the topic form. Only a topic's
  author sees edit and delete controls. The server independently enforces
  authentication and ownership.
- Topic requests contain only `title` and `description`. The API supplies
  `author_id` and the author's username as `author` in topic responses.
- Open a topic title to read its posts, newest first. Signed-in users can
  select **Create a post**, enter a title and body, and select **Publish post**.
  Authors can edit their own posts inline or confirm deletion. Deleting a post
  also removes its comments.
- A protected request returning `401` clears the session and asks the user to sign
  in. A `403` keeps the session and displays a permission error. Failed
  saves preserve the form values while the form remains available.
- Delete asks for confirmation because deleting a topic also removes its posts
  and comments. Lists update after successful writes without a page reload.

## Checks

```bash
npm run build
npm run lint
npm test
npm run test:browser
```

`npm test` checks the shared API client's JSON requests, cookie configuration,
empty responses, and error handling. Browser tests start a temporary Vite server
and intercept every `/api` request with isolated fixtures; they do not access the
real forum database or require the Go server to be running. They cover account
flows, reload persistence, topic and post writes, ownership controls, error retries,
expired sessions, stale list responses, account switching, and mobile layout.

Browser tests use Playwright Chromium when installed, otherwise Google Chrome.
To install the bundled browser once:

```bash
npx playwright install chromium
```

The browser suite saves a desktop screenshot to the system temporary directory
and prints its path. `BROWSER_SCREENSHOT_PATH` can override the destination.
