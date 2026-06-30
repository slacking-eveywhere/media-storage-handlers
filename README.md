# Media Storage Handler

A Go application that reflects posix media folders (local disk or Samba share)
into a PostgreSQL database with rich, type-aware attributes and renders them in
a [Bubble Tea](https://github.com/charmbracelet/bubbletea) TUI that can be
operated locally or over SSH.

See [SPECS.md](SPECS.md) for the full specification.

## Concepts

A watched folder is assigned one of five media **TYPE**s. Each type has its own
layout and metadata rules:

| Type       | Expected layout                                         | Key metadata            |
|------------|---------------------------------------------------------|-------------------------|
| `movie`    | `Title (Year)/Title (Year).ext` (+ optional `.srt`)     | year, subtitle, container |
| `serie`    | `Title (Year)/SxxEyy Episode.ext`                       | year, episodes          |
| `music`    | `Artist/Album/NN - Track.ext` (+ `cover.jpg`)           | artist, album, track    |
| `ebook`    | `Author/Book.ext` or `Collection/Author/Book.ext`       | author, collection, format |
| `document` | any file (default)                                      | posix attributes        |

## Architecture

```
src/
├── main.go                     CLI: list | scan | seed | tui | serve | migrate
├── internal/
│   ├── media/                  pure domain model + parsing (no I/O)
│   ├── scanner/                walk a folder by TYPE -> []media.Item (disk reads)
│   ├── store/                  PostgreSQL persistence — the source of truth
│   ├── app/                    Repo adapter binding store (DB) + scanner (disk)
│   └── config/                 environment configuration
├── ssh/                        wish-based SSH front-end
└── ui/                         three-pane Bubble Tea model (reads via Repo)
    ├── modal/  footer/  colors/
```

The `media` and `scanner` packages are side-effect free (filesystem reads only)
and fully unit tested. The TUI reads folders and items exclusively through the
`Repo` interface, which is served from the database; it never touches the
filesystem itself. The `ui` model is drivable headless (with an in-memory Repo),
which the GUI smoke test relies on.

## Requirements

- Go 1.25+
- Docker + Docker Compose (for the PostgreSQL/pgAdmin dev stack)

## Quick start

The database is the single source of truth, so the TUI needs it running and
seeded:

```bash
make gen-fixtures      # build a realistic demo media tree under tests/data_dir
make tui               # brings up postgres, seeds it, then opens the TUI
```

`make tui` is a convenience that runs `db-up` + `seed` first. To do it by hand:

```bash
make db-up             # postgres on :5432, pgAdmin on :5050
make seed              # register + scan the demo folders into the DB
./bin/msh tui          # reads everything from the database
```

Serve over SSH:

```bash
make serve             # then: ssh -p 23234 localhost
```

## CLI

PostgreSQL is authoritative; `tui` and `serve` read only from it and fail fast
when it is unreachable.

```
msh list   --type TYPE --root PATH                     Preview a scan (filesystem only)
msh scan   --type TYPE --name NAME --root PATH          Scan a folder and persist to the DB
msh seed   --data DIR                                   Register + scan the demo subfolders
msh tui    [--dsn DSN]                                  Launch the TUI (reads the DB)
msh serve  [--dsn DSN] [--host H] [--port P]            Serve the TUI over SSH (reads the DB)
msh migrate                                             Initialise schema + stored procedures
```

The filesystem is read only by `list`/`scan`/`seed` and when adding a folder in
the TUI (path validation). Everything the TUI displays comes from the database.

All SQL is implemented as PostgreSQL routines in
`src/internal/store/procedures.sql`; the Go code only calls them. On startup
`tui`/`serve` initialise the database (schema + procedures) and exit with status
1 if that fails.

## Make targets

| Target              | Description                                               |
|---------------------|-----------------------------------------------------------|
| `make build`        | Build the `msh` binary into `bin/`                        |
| `make tui` / `run`  | Bring up + seed the DB, then launch the TUI               |
| `make serve`        | Bring up + seed the DB, then serve the TUI over SSH       |
| `make seed`         | Register + scan the demo folders into the DB              |
| `make scan`/`list`  | Scan/list a folder (`TYPE`, `ROOT`, `NAME` overridable)   |
| `make migrate`      | Apply the database schema                                 |
| `make gen-fixtures` | Regenerate the demo media tree                            |
| `make test`         | Unit tests (DB test skips without `TEST_DATABASE_URL`)    |
| `make test-integration` | All tests including the PostgreSQL store test         |
| `make test-gui`     | Technical GUI smoke test (`tests/gui_smoke.sh`)           |
| `make docker`       | Build the application Docker image                        |
| `make db-up`/`db-down` | Start/stop the postgres + pgAdmin dev stack            |
| `make db-purge`     | Stop the stack and delete its bind-mounted data on disk   |
| `make stack-up`     | Start the full stack including the app over SSH           |
| `make fmt` / `vet`  | Format / vet the code                                     |

## Tests

- **Unit** (`make test`): `media` parsing rules and `scanner` listing of
  documents, movies, series and music from a hermetic fixture tree.
- **Integration** (`make test-integration`): round-trips media items through
  PostgreSQL; skipped automatically when no database is configured.
- **GUI** (`make test-gui`): a script builds the binary, regenerates the fixture
  tree, exercises the CLI, then drives the TUI model through its panes asserting
  that parsed media titles and metadata render.

## Fixtures

`gen_folder_structure.sh [TARGET_DIR]` builds a realistic tree. Files are tiny
placeholders by default; set `USE_FFMPEG=1` to synthesise decodable media when
`ffmpeg` is installed.

## Keybindings

- `TAB` / `Shift+TAB` — cycle panes
- `↑/↓` or `k/j` — navigate
- `t` — change the TYPE of the selected folder (Folders pane)
- `s` — scan the selected folder from disk into the database (Folders pane)
- `r` — refresh from the database (Folders pane)
- `ENTER` — add/edit a watched folder (Folders pane)
- `ESC` / `Ctrl+C` — quit

## License

MIT
