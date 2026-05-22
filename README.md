# TXT Blog

TXT Blog is a small Go web app that turns `.txt` files in `posts/` into a simple chapter reader. It serves a home page with all posts, individual post pages, previous/next chapter navigation, light/dark theme switching, and reader font-size controls.

The project uses only the Go standard library. There are no frontend build tools, package managers, or external runtime dependencies.

## Repository Layout

```text
.
|-- go.mod
|-- main.go
|-- posts/
|-- static/
|   |-- style.css
|   `-- theme.js
`-- templates/
    |-- index.html
    |-- post.html
    `-- post_nav.html
```

- `main.go` loads posts, renders text content to HTML, registers HTTP routes, and starts the server.
- `posts/` contains the source `.txt` files used as chapters/posts.
- `templates/` contains the HTML templates for the index page, post page, and previous/next navigation.
- `static/style.css` contains the reader layout and light/dark theme styles.
- `static/theme.js` stores the selected theme and reader font scale in `localStorage`.

## Requirements

- Go 1.24 or newer

## Run Locally

From the repository root:

```sh
go run .
```

The server listens on port `8080` by default:

```text
http://localhost:8080
```

To use another address or port, set `ADDR`:

```sh
ADDR=:3000 go run .
```

You can also bind to a specific host:

```sh
ADDR=127.0.0.1:3000 go run .
```

On startup, the app logs the local URL and, when available, a LAN URL for testing from another device on the same network.

## Routes

- `/` - index page listing all loaded posts.
- `/post/{slug}` - reader page for one post.
- `/static/*` - static CSS and JavaScript assets.

Unknown app routes render a custom `404` page with links back into the chapter list.

## Adding Posts

Add a `.txt` file to the `posts/` directory, then restart the server.

Example:

```text
posts/944 gpt.txt
```

Posts are loaded only at startup, so changes to files are not picked up until the app restarts.

## Post Ordering

Posts with filenames that start with a number are sorted by that leading number:

```text
936 gpt.txt
937 gpt.txt
943 gpt.txt
```

Files without a leading number are sorted alphabetically after numbered posts.

## Slugs

Post URLs are generated from filenames:

- The `.txt` extension is removed.
- Text is lowercased.
- Non-letter and non-number characters become dashes.
- Empty slugs fall back to `post`.
- Duplicate slugs get a numeric suffix.

For example:

```text
936 gpt.txt -> /post/936-gpt
Journey to floor 10. Chapter 1.txt -> /post/journey-to-floor-10-chapter-1
```

## Post Formatting

The renderer supports a small subset of Markdown-like text:

- `# Heading`, `## Heading`, and `### Heading`
- `**bold**`
- `*italic*`
- Blank lines separate paragraphs.
- Consecutive non-empty lines inside a paragraph are joined with line breaks.

The post title is chosen from the first non-empty line when it is either:

- A heading, such as `### Chapter 943: The Great Expedition (4)`
- A bold line, such as `**Episode 936 - The Hall (4)**`

If neither form is found, the filename without `.txt` is used as the title.

## Development Notes

Useful commands:

```sh
go test ./...
go run .
```

There are currently no test files, so `go test ./...` mainly checks that the application builds.

Because the renderer intentionally supports only a small formatting subset, use plain text files and avoid relying on full Markdown features such as links, lists, images, blockquotes, or code fences unless support is added in `main.go`.
