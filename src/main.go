// Command media-storage-handler (msh) scans posix media folders, reflects their
// contents into PostgreSQL with rich attributes, and renders them in a Bubble
// Tea TUI that can be served locally or over SSH.
//
// PostgreSQL is the single source of truth. The `tui` and `serve` commands read
// exclusively from the database; the filesystem is only read by `scan`/`seed`
// (population) and when adding a folder in the TUI (path validation).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/slacking-eveywhere/media-storage-handler/internal/app"
	"github.com/slacking-eveywhere/media-storage-handler/internal/config"
	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
	"github.com/slacking-eveywhere/media-storage-handler/internal/scanner"
	"github.com/slacking-eveywhere/media-storage-handler/internal/store"
	sshserver "github.com/slacking-eveywhere/media-storage-handler/ssh"
	"github.com/slacking-eveywhere/media-storage-handler/ui"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "list":
		err = cmdList(os.Args[2:])
	case "scan":
		err = cmdScan(os.Args[2:])
	case "seed":
		err = cmdSeed(os.Args[2:])
	case "tui":
		err = cmdTUI(os.Args[2:])
	case "serve":
		err = cmdServe(os.Args[2:])
	case "migrate":
		err = cmdMigrate(os.Args[2:])
	case "-h", "--help", "help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `media-storage-handler (msh)

PostgreSQL is the source of truth; the TUI reads only from it.

Usage:
  msh list   --type TYPE --root PATH          Preview a scan (filesystem only)
  msh scan   --type TYPE --name NAME --root PATH
                                              Scan a folder and persist to the DB
  msh seed   --data DIR                       Register + scan the demo subfolders
  msh tui    [--dsn DSN]                      Launch the TUI (reads the DB)
  msh serve  [--dsn DSN] [--host H] [--port P]
                                              Serve the TUI over SSH (reads the DB)
  msh migrate                                 Apply the database schema

TYPE is one of: document, movie, serie, music, ebook
`)
}

func resolveType(s string) media.Type {
	t, _ := media.ParseType(s)
	return t
}

// openStore opens, pings and initialises the database (schema + stored
// procedures). Because the database is the source of truth, the commands that
// need it fail fast when it is unreachable or cannot be initialised.
func openStore(dsn string) (*store.Store, error) {
	st, err := store.Open(dsn)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := st.Ping(ctx); err != nil {
		_ = st.Close()
		return nil, fmt.Errorf("database unreachable (%s): %w", dsn, err)
	}
	if err := st.Init(ctx); err != nil {
		_ = st.Close()
		return nil, fmt.Errorf("database init failed: %w", err)
	}
	return st, nil
}

// initDatabase performs the explicit pre-launch initialisation required before
// the TUI starts: it ensures the schema and stored procedures are loaded. Any
// failure is fatal — the process logs the cause and exits with status 1.
func initDatabase(dsn string) *store.Store {
	log.Printf("initializing database %s", dsn)
	st, err := openStore(dsn)
	if err != nil {
		log.Printf("init error: %v", err)
		os.Exit(1)
	}
	log.Print("database ready: schema and stored procedures loaded")
	return st
}

func cmdList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	typeStr := fs.String("type", "document", "media type")
	root := fs.String("root", "", "folder to scan")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *root == "" {
		return fmt.Errorf("--root is required")
	}

	items, err := scanner.Scan(*root, resolveType(*typeStr))
	if err != nil {
		return err
	}
	printItems(items)
	fmt.Printf("\n%d items found in %s (type %s)\n", len(items), *root, resolveType(*typeStr))
	return nil
}

func printItems(items []media.Item) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "TYPE\tTITLE\tSIZE\tDETAILS")
	for _, it := range items {
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\n", it.Type, it.Title, it.Size, summarise(it))
	}
	_ = w.Flush()
}

func summarise(it media.Item) string {
	switch it.Type {
	case media.Movie:
		return "year=" + it.Meta["year"]
	case media.Serie:
		return "episodes=" + it.Meta["episodes"]
	case media.Music:
		return it.Meta["artist"] + " / " + it.Meta["album"]
	case media.Ebook:
		return it.Meta["author"] + " (" + it.Meta["format"] + ")"
	default:
		return "." + it.Meta["extension"]
	}
}

func cmdScan(args []string) error {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	typeStr := fs.String("type", "document", "media type")
	name := fs.String("name", "", "watched folder name")
	root := fs.String("root", "", "folder to scan")
	dsn := fs.String("dsn", config.DSN(), "database connection string")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *root == "" {
		return fmt.Errorf("--root is required")
	}
	if *name == "" {
		*name = filepath.Base(*root)
	}

	t := resolveType(*typeStr)
	items, err := scanner.Scan(*root, t)
	if err != nil {
		return err
	}

	st, err := openStore(*dsn)
	if err != nil {
		return err
	}
	defer st.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	folderID, n, err := st.SaveItems(ctx, *name, *root, t, items)
	if err != nil {
		return err
	}
	fmt.Printf("persisted %d %s items from %s (folder #%d)\n", n, t, *root, folderID)
	return nil
}

// cmdSeed registers and scans the conventional demo subdirectories into the
// database so the TUI has data to render.
func cmdSeed(args []string) error {
	fs := flag.NewFlagSet("seed", flag.ExitOnError)
	data := fs.String("data", "tests/data_dir", "base directory holding typed subfolders")
	dsn := fs.String("dsn", config.DSN(), "database connection string")
	if err := fs.Parse(args); err != nil {
		return err
	}

	st, err := openStore(*dsn)
	if err != nil {
		return err
	}
	defer st.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	mapping := []struct {
		dir, name string
		t         media.Type
	}{
		{"movies", "Movies", media.Movie},
		{"series", "Series", media.Serie},
		{"music", "Music", media.Music},
		{"ebooks", "Ebooks", media.Ebook},
		{"documents", "Documents", media.Document},
	}

	total := 0
	for _, m := range mapping {
		root := filepath.Join(*data, m.dir)
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		items, err := scanner.Scan(root, m.t)
		if err != nil {
			return err
		}
		_, n, err := st.SaveItems(ctx, m.name, root, m.t, items)
		if err != nil {
			return err
		}
		fmt.Printf("seeded %-9s %3d items from %s\n", m.name, n, root)
		total += n
	}
	fmt.Printf("seed complete: %d items across the demo folders\n", total)
	return nil
}

func cmdMigrate(args []string) error {
	fs := flag.NewFlagSet("migrate", flag.ExitOnError)
	dsn := fs.String("dsn", config.DSN(), "database connection string")
	if err := fs.Parse(args); err != nil {
		return err
	}
	st, err := openStore(*dsn)
	if err != nil {
		return err
	}
	defer st.Close()
	fmt.Println("database initialized: schema and stored procedures loaded")
	return nil
}

func cmdTUI(args []string) error {
	fs := flag.NewFlagSet("tui", flag.ExitOnError)
	dsn := fs.String("dsn", config.DSN(), "database connection string")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// Initialise the database before starting the TUI; aborts with exit 1 on
	// any error.
	st := initDatabase(*dsn)
	defer st.Close()

	p := tea.NewProgram(ui.New(app.NewRepo(st)), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	dsn := fs.String("dsn", config.DSN(), "database connection string")
	host := fs.String("host", config.Getenv("MSH_HOST", "0.0.0.0"), "bind host")
	port := fs.String("port", config.Getenv("MSH_PORT", "23234"), "bind port")
	hostKey := fs.String("host-key", config.Getenv("MSH_HOST_KEY", ".ssh/id_ed25519"), "ssh host key path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// Initialise the database before serving; aborts with exit 1 on any error.
	st := initDatabase(*dsn)
	defer st.Close()

	srv := sshserver.Server{
		Host:        *host,
		Port:        *port,
		HostKeyPath: *hostKey,
		Repo:        app.NewRepo(st),
	}
	return srv.ListenAndServe()
}
