# Phase 11 — Practice tasks (File I/O, JSON, HTTP, CLI)

1. **Copy file** — `copyFile(src, dst string) error` using `io.Copy` + defer close.
2. **Line count** — Count lines in a text file with `bufio.Scanner`; handle empty file.
3. **JSON append** — Read `[]User` from JSON file, append one user, write back pretty-printed.
4. **CSV report** — Read CSV with header `name,score`; compute average score; write `summary.txt`.
5. **Env config** — Read `PORT` from environment with default `8080`; print listening address.
6. **flag mini-CLI** — `flag.String`, `flag.Int`, `flag.Parse`; print parsed values (subcommand-style optional).
7. **HTTP GET JSON** — `http.Get` public API (e.g. `https://httpbin.org/json`), decode into `map[string]any` or struct.
8. **Serve static** — `http.FileServer` for a temp directory with one `index.html`.
9. **Read large file** — Stream read: print every 1000th line without loading whole file into memory.
10. **XML sample** — Define struct matching tiny XML (`encoding/xml`); marshal and unmarshal round-trip.

**Stretch:** `mime/multipart` or simple file upload handler (advanced).

**Note:** Phase plan mentioned YAML — optional: add `gopkg.in/yaml.v3` in a scratch module for `Unmarshal` of a config file.
