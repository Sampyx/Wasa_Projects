# WASAText

WASAText is a web messaging application developed for the Web and Software Architecture (WASA) course at Sapienza University of Rome. Starting from the course's **Fantastic coffee (decaffeinated)** template, I implemented the chat interface, REST API, and database operations for individual and group conversations.

The application uses a **Vue 3** frontend, a **Go** backend, and **SQLite** for storing users, conversations, messages, and reactions.

## Features

- **User profiles:** log in with a username, create an account on first login, and update your username and profile photo.
- **Individual chats:** search for other users and start a conversation.
- **Group chats:** create groups, update their name and photo, and manage members.
- **Messages:** send text and images, reply to messages, forward them to other chats, and delete your own messages.
- **Reactions:** add and remove emoji reactions and see who reacted.
- **Read receipts:** display message read status.
- **Automatic updates:** refresh conversations and the active chat every six seconds through polling.

Login uses the course project's simplified username-based flow, without passwords.

## Technology and structure

The frontend uses Vue Router for navigation, Axios for API requests, and Bootstrap for styling. The Go backend exposes HTTP endpoints and stores application data in SQLite. The API specification is available in [doc/api.yaml](doc/api.yaml).

- `webui/`: Vue frontend, including login, chat, and profile views.
- `service/api/`: HTTP handlers for login, profiles, chats, messages, reactions, and groups.
- `service/database/`: SQLite schema and database operations.
- `service/struct_types/`: shared Go data structures.
- `cmd/webapi/`: backend entry point and configuration.
- `cmd/healthcheck/`: health-check utility provided by the template.
- `doc/`: OpenAPI documentation.
- `demo/`: example backend configuration.
- `vendor/`: vendored Go dependencies.
- `Dockerfile.backend`, `Dockerfile.frontend`, and `docker-compose.yml`: container builds and local deployment.

## Run with Docker

With Docker and Docker Compose installed, run from the repository root:

```shell
docker compose up --build
```

- Frontend: [http://localhost:8080](http://localhost:8080)
- Backend API: [http://localhost:3000](http://localhost:3000)

The frontend container serves the built application with Nginx. The current Compose configuration stores the SQLite database inside the backend container; it does not configure a persistent volume.

## Run in development mode

The backend requires Go 1.21 or later and a C compiler for the SQLite driver. From the repository root:

```shell
go run ./cmd/webapi/
```

The API listens on port `3000` and creates `decaf.db` in the working directory by default.

For the frontend, use Node.js 20 and the repository's Yarn 4.5.0 release. The checked-in Yarn configuration targets Linux, so use Linux or WSL for this workflow. In another terminal:

```shell
cd webui
node .yarn/releases/yarn-4.5.0.cjs run dev
```

Open the address printed by Vite. The frontend is configured to call `http://localhost:3000` in `webui/vite.config.js`.

Alternatively, `./open-node.sh` opens a temporary Node.js 20 container from a Linux/WSL shell. Inside it, run the same Yarn command above without the `cd webui` step.

## Build

Build the backend from the repository root:

```shell
go build ./cmd/webapi/
```

Build and preview the frontend from `webui/` using the Linux/WSL environment described above:

```shell
node .yarn/releases/yarn-4.5.0.cjs run build-prod
node .yarn/releases/yarn-4.5.0.cjs run preview
```

The production frontend is generated in `webui/dist/`. Keep the backend running when previewing the application.

To embed the frontend in the Go executable, run `build-embed` from `webui/`, then build from the repository root:

```shell
go build -tags webui ./cmd/webapi/
```

## Dependencies

Go dependencies are vendored in `vendor/`. After changing them with `go get` or `go mod tidy`, run `go mod vendor` and commit the updated files.

Frontend dependencies and the Yarn release are stored in `webui/.yarn/`. Keep that directory and `webui/yarn.lock` in version control when updating dependencies.

## Credits and license

The initial project structure comes from the WASA course's **Fantastic coffee (decaffeinated)** template.

See [LICENSE](LICENSE).
