# CVWO Assignment Sample Golang App

This sample Golang app is provided to help you experiment and practice web development fundamentals.
It shows how certain functionality can be implemented.
However, do note that this is **far from a model example**.
After all, we want to see how you maximise your learning in web development
and good software development practices.

## Getting Started

### Installing Go

Download and install Go by following the instructions [here](https://go.dev/doc/install).

### Running the app
1. [Fork](https://docs.github.com/en/get-started/quickstart/fork-a-repo#forking-a-repository) this repo.
2. [Clone](https://docs.github.com/en/get-started/quickstart/fork-a-repo#cloning-your-forked-repository) **your** forked repo.
3. Open your terminal and navigate to the directory containing your cloned project.
4. Run `go run cmd/server/main.go` and head over to http://localhost:8000/users to view the response.


### Navigating the code
This is the main file structure. Note that this is simply *one of* various paradigms to organise your code, and is just a bare starting point.
```
.
├── cmd
│   ├── server
├── internal
│   ├── api         # Encapsulates types and utilities related to the API
│   ├── dataacess   # Data Access layer accesses data from the database
│   ├── database    # Encapsulates the types and utilities related to the database
│   ├── handlers    # Handler functions to respond to requests
│   ├── models      # Definitions of objects used in the application
│   ├── router      # Encapsulates types and utilities related to the router
│   ├── routes      # Defines routes that are used in the application
├── README.md
├── go.mod
└── go.sum
```

Main directories/files to note:
* `cmd` contains the main entry point for the application
* `internal` holds most of the functional code for your project that is specific to the core logic of your application
* `README.md` is a form of documentation about the project. It is what you are reading right now.
* `go.mod` contains important metadata, for example, the dependencies in the project. See [here](https://go.dev/ref/mod) for more information
* `go.sum` See [here](https://go.dev/ref/mod) for more information

Try changing some source code and see how the app changes.

## Authentication API

Authentication uses username/password credentials and SQLite-backed SCS sessions.
Run the Go server from the repository root with `go run cmd/server/main.go`.

| Method | Endpoint | Successful response |
| --- | --- | --- |
| POST | `/api/auth/register` | `201` and `{ "id": 1, "username": "alice" }`; signs in automatically |
| POST | `/api/auth/login` | `200` and the current user; rotates the session token |
| GET | `/api/auth/me` | `200` and the current user, or `401` when signed out |
| POST | `/api/auth/logout` | `204`; destroys the session and expires its cookie |

Registration and login require `Content-Type: application/json` and a body like:

```json
{ "username": "alice", "password": "a long test passphrase" }
```

Usernames are case-sensitive and contain 3–30 ASCII letters, numbers, or underscores.
Surrounding username whitespace is trimmed. New passwords must contain 15–128
Unicode characters; their whitespace and case are preserved. Passwords are stored
as salted Argon2id hashes and are never included in API responses.

Errors use `{ "error": "message" }`. Invalid registration input returns `400`,
duplicate usernames return `409`, and invalid logins return `401` with the same
message for an unknown username and a wrong password. Requests over 8 KiB return
`413`; unsupported content types return `415`.

For example, register and save the cookie, then check the current user:

```bash
curl -i -c /tmp/talkingbeats-cookies.txt \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"a long test passphrase"}' \
  http://localhost:8000/api/auth/register

curl -i -b /tmp/talkingbeats-cookies.txt http://localhost:8000/api/auth/me

curl -i -X POST -b /tmp/talkingbeats-cookies.txt \
  -c /tmp/talkingbeats-cookies.txt http://localhost:8000/api/auth/logout
```

## Authentication and ownership

Protected routes load the session's user from the database into the request
context. Missing, expired, or deleted-user sessions return `401`. A session for
a deleted user is destroyed. `/api/auth/me` uses this same authentication
middleware. Topic listing remains public.

| Method | Endpoint | Access | Successful response |
| --- | --- | --- | --- |
| GET | `/api/topics` or `/topics` | Public | `200` and a topic array |
| POST | `/api/topics` | Signed in | `201` and the created topic |
| PUT | `/api/topics/{topicID}` | Topic author | `200` and the updated topic |
| DELETE | `/api/topics/{topicID}` | Topic author | `204` with an empty body |

Create and update requests require JSON containing only `title` and `description`:

```json
{ "title": "Favourite albums", "description": "Share your recommendations." }
```

Titles must contain 1–200 characters and descriptions 1–10000 characters after
trimming surrounding whitespace. Bodies are limited to 64 KiB. Author fields
supplied by the client are rejected: the server takes the author ID from the
authenticated session. Responses include numeric `author_id` and the author's
username as `author`, alongside `id`, `title`, `description`, and `date_created`.

Editing or deleting another user's topic returns `403`; nonexistent resources
return `404`, and invalid resource IDs return `400`. Update and delete queries
also constrain the author ID in SQL. Ownership cannot be transferred through
these endpoints.

`internal/middleware.Auth.RequireOwnership` also supports `PostResource` and
`CommentResource` for future post and comment write routes. Apply it after
`RequireAuthentication`, using the matching Chi URL parameter name. It checks
the resource's own author, rather than the parent topic or post's author. Request
handlers can retrieve the authenticated user with `middleware.CurrentUser`.

On server startup, existing `topics.author` values are migrated to integer
`topics.author_id` references in a transaction. Topic IDs, timestamps, posts,
comments, accounts, and sessions are preserved. Invalid foreign-key references
cause migration to roll back instead of reassigning ownership or losing data.

Run `go test ./...` for credential, authorization, and migration tests. Tests use
temporary databases. CSRF protection, request throttling, and production
HTTPS/cookie configuration remain separate work.

## Next Steps

* This project uses [go-chi](https://github.com/go-chi/chi) as a web framework. Feel free to explore other web frameworks such as [gin-gonic](https://github.com/gin-gonic/gin). Compare their pros and cons and use whatever that best justifies the trade-offs.
* Read up more on the [MVC framework](https://developer.mozilla.org/en-US/docs/Glossary/MVC) which this code is designed upon.
* Sometimes, code formatting can get messy and opiniated. Do see how you can incoporate [linters](https://github.com/golangci/golangci-lint) to format your code.
