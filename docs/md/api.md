# Lua API

Everything lives in the global table `merodi`.
Paths are relative to the project root unless noted.

## Overview

| Name                                     | Purpose                                       |
|------------------------------------------|-----------------------------------------------|
| `merodi.action()`                        | The running command                           |
| `merodi.args()`                          | Return Merodi's CLI arguments.                |
| `merodi.hook(name, fn)`                  | Register a hook                               |
| `merodi.abort()`                         | Skip the current page                         |
| `merodi.build_mode()`                    | The build mode                                |
| `merodi.jinja.*`                         | Variables for templates                       |
| `merodi.config.*`                        | Values from `config.toml`                     |
| `merodi.log.*`                           | Print messages                                |
| `merodi.compile.*`                       | Convert Markdown from Lua                     |
| `merodi.watch.add(path)`                 | Watch another path                            |
| `merodi.watch.add_recursive(dir)`        | Watch a folder and its subfolders             |
| `merodi.watch.http(host, port)`          | Start the live reload server                  |
| `merodi.watch.http_mount(dir, route)`    | Serve a folder at a route                     |
| `merodi.set_gc_percent(percent)`         | Tune the Go garbage collector                 |
| `merodi.enable.*`, `merodi.disable.*`    | Markdown features and attribute filters       |

## merodi.action

```lua
merodi.action()   -- "build", "watch" or "hook"
```

Returns the command that is running.
Plugins are not loaded for `init` and `clean`, so those never show up.

## merodi.hook

```lua
merodi.hook(name, function(...) end)
```

Registers `fn` for the hook `name`.
One function per name: a second call with the same name replaces the first.
Hook names and arguments are listed in [Build and hooks](hooks.html#all-hooks).

## merodi.abort

```lua
merodi.abort()
```

Stops the current page.
Nothing is written for it, the `on_abort` hook runs, and the build continues with the next file.
Use it inside a hook only.

## merodi.build_mode

```lua
merodi.build_mode()
```

Returns `"release"` for `--release`, `"Draft"` otherwise.
`"Draft"` has a capital D, so compare against `"release"` and treat everything else as draft.

The content and paths of the current page are passed to the [hooks](hooks.html#all-hooks).

## merodi.jinja

Variables for templates.

```lua
merodi.jinja.set("key", value)
merodi.jinja.get("key")
```

`set` takes a string, number, boolean, table or function.
A Lua list becomes a Jinja list, any other table a mapping.
`set(key, nil)` removes the key.
A function can be called from templates; it must return a value and takes no keyword arguments.
Self-referencing tables are an error.
Use it as `{{ key }}` in pages.

`get` returns a copy of the value, or `nil` for a missing key.

## merodi.config

Read-only values from `config.toml`.

| Name                              | Value                  |
|-----------------------------------|------------------------|
| `merodi.config.project.name`      | Project name           |
| `merodi.config.project.version`   | Project version        |
| `merodi.config.project.description` | Project description  |
| `merodi.config.tree.markdown`     | Markdown source folder |
| `merodi.config.tree.templates`    | Templates folder       |
| `merodi.config.tree.plugins`      | Plugins folder         |
| `merodi.config.tree.draft_dest`   | Draft output folder    |
| `merodi.config.tree.release_dest` | Release output folder  |

## merodi.log

| Function                | Output                                                      |
|-------------------------|-------------------------------------------------------------|
| `merodi.log.info(text)` | `[INFO]: text`                                              |
| `merodi.log.warn(text)` | `[WARN]: text`, the build goes on                           |
| `merodi.log.die(text)`  | `[ERROR]: text`, then Merodi exits with status 1 at once    |

## merodi.compile

Convert Markdown without writing a file.
The extensions you enabled apply.

```lua
merodi.compile.convert("# Hello\nSome **markdown**")
merodi.compile.mdtohtml("# Hello\nSome **markdown**")
```

- `convert(markdown)` runs Jinja, then Markdown, and returns the HTML
- `mdtohtml(markdown)` runs Markdown only, with no Jinja, and returns the HTML

Neither wraps the result in a full document.
Trailing newlines are removed.

## merodi.watch

```lua
merodi.watch.add("config.toml")
merodi.watch.add_recursive("src/md")
```

- `add(path)` watches a file, or a folder without its subfolders
- `add_recursive(dir)` watches a folder and all its subfolders, including ones created later

Without any `add` or `add_recursive` call, `watch` uses the `markdown` folder, without its subfolders.
A path that does not exist is an error.
See [Watching](hooks.html#watching).

### Live reload server

```lua
merodi.watch.http("localhost", "8080")
merodi.watch.http_mount("assets", "/assets")
```

`http(host, port)` makes `merodi watch` start a web server.
Both arguments are strings and neither can be empty.
The server serves `draft_dest` at `/`, even with `--release`.

It adds a small script to every `.html` page it serves, and to its error pages.
The script keeps a WebSocket open, so your hook can [reload the browser](hooks.html#live-reload).
The files on disk are not changed.
The path `/merodi_events` is used by the server.

`http_mount(dir, route)` also serves the folder `dir` at `route`:

- `dir` is relative to the project root
- the route `/` serves `dir` instead of `draft_dest`
- if two folders use the same route, only one of them is served
- mounting the same folder again replaces its route

A mounted folder is not watched.
Add it with `add_recursive` if changes in it should call your hook.

## merodi.set_gc_percent

```lua
merodi.set_gc_percent(200)
```

Sets the Go garbage collector percentage.
Merodi sets it to `400` by default.
A lower value uses less memory but collects more often.

## merodi.enable

Turns on a Markdown feature.
Call the name as a function: `merodi.enable.GFM()`.
An unknown name is an error.
See [Writing pages](markdown.html) for what each does.

Extensions:

`GFM`, `Table`, `Strikethrough`, `Linkify`, `TaskList`, `DefinitionList`, `Footnote`, `Typographer`, `CJK`, `HTMLAttr`

Parser options:

`AutoHeadingID`, `EscapedSpace`

Core parsers, already active by default:

`SetextHeading`, `ThematicBreak`, `List`, `ListItem`, `CodeBlock`, `ATXHeading`, `FencedCodeBlock`, `Blockquote`, `HTMLBlock`, `Paragraph`, `CodeSpan`, `Link`, `AutoLink`, `RawHTML`, `Emphasis`

## merodi.disable

Switches off the attribute filter of an element, so any attribute written with `HTMLAttr` is kept for it.
Call the name as a function: `merodi.disable.GlobalAttribute()`.

| Name                  | Element                         |
|-----------------------|---------------------------------|
| `GlobalAttribute`     | all elements                    |
| `HeadingAttribute`    | headings                        |
| `BlockquoteAttribute` | block quotes                    |
| `CodeAttribute`       | code                            |
| `EmphasisAttribute`   | emphasis                        |
| `ImageAttribute`      | images                          |
| `LinkAttribute`       | links                           |
| `ListAttribute`       | lists                           |
| `ListItemAttribute`   | list items                      |
| `ParagraphAttribute`  | paragraphs                      |
| `ThematicAttribute`   | thematic breaks (`---`)         |
