{% set page_title = "Build and hooks - Merodi" %}
{% set description = "The build pipeline step by step and the hooks you can attach to it." %}
{% include "head.md" %}
{% raw %}

# Build and hooks

A hook is a Lua function that Merodi calls at a fixed point of the build. Register one with `merodi.hook(name, function)`.

## The pipeline

For each Markdown file, in this order:

| # | What happens                                | Hook runs afterwards | `page.content` holds                                    |
|---|---------------------------------------------|----------------------|---------------------------------------------------------|
| 1 | Source and output paths are worked out      | `before_read`        | not passed                                              |
| 2 | The Markdown file is read                   | `read_md`            | the raw Markdown                                        |
| 3 | Jinja is applied                            | `apply_doc_jinja`    | Markdown, after Jinja ran                               |
| 4 | Markdown is converted to HTML               | `doc_content`        | the HTML (a full document if `{% document %}` was used) |
| 5 | The output is ready                         | `before_write`       | the same HTML                                           |
| 6 | The file is written                         | `after_write`        | not passed                                              |

Files that are not Markdown are copied with no hooks.

## Changing a page

Page hooks receive a table, here called `page`. Assign a string to one of its fields and Merodi reads it back when the hook returns.

- Change the Markdown before Jinja in `read_md`
- Change the Markdown after Jinja in `apply_doc_jinja`
- Change the final HTML in `doc_content` or `before_write`

```lua
merodi.hook("doc_content", function(page)
	page.content = page.content:gsub("</body>", "<!-- end -->\n</body>", 1)
end)
```

## Paths

`page.mdpath` is the absolute path of the source file. `page.htmlpath` is the absolute path of the output file. Change the output by assigning `page.htmlpath` in `apply_doc_jinja`, `doc_content` or `before_write`. Missing folders are created.

## Skipping a page

`merodi.abort()` stops the current page. Nothing is written for it, `on_abort` runs, and the build goes on with the next file.

```lua
merodi.hook("before_read", function(page)
	if page.mdpath:find("/drafts/", 1, true) then
		merodi.abort()
	end
end)

merodi.hook("on_abort", function()
	merodi.log.info("page skipped")
end)
```

Call `merodi.abort` only inside a hook that belongs to a page.

## All hooks

| Hook              | When                                              | Arguments        |
|-------------------|---------------------------------------------------|------------------|
| `before_read`     | Before a Markdown file is read                    | `page`: `mdpath` |
| `read_md`         | After the Markdown was read                       | `page`: `mdpath`, `content` |
| `apply_doc_jinja` | After Jinja ran                                   | `page`: `mdpath`, `htmlpath`, `content` |
| `doc_content`     | After Markdown became HTML                        | `page`: `mdpath`, `htmlpath`, `content` |
| `before_write`    | Before the output file is written                 | `page`: `mdpath`, `htmlpath`, `content` |
| `after_write`     | After the output file was written                 | `page`: `mdpath`, `htmlpath` |
| `on_abort`        | After `merodi.abort()` skipped a page             | none             |
| `on_start_watching` | When `merodi watch` starts                      | none             |
| `on_file_changed` | When a watched file changes                       | `mode`, `path`, `server` |
| any other name    | When you run `merodi hook <name> ...`             | the extra words  |

Only one function can be registered per name. Registering a name again replaces the earlier function.

## Custom commands

A hook with your own name becomes a command:

```lua
merodi.hook("deploy", function(target)
	os.execute("rsync -av build/release/ " .. target)
end)
```

```sh
merodi hook deploy me@example.com:/var/www/site
```

Each word after the hook name is passed to the function as a string. A name with no registered function does nothing.

## Watching

```sh
merodi watch
```

`merodi watch` watches the `markdown` folder, or the paths you add with `merodi.watch.add(path)` and `merodi.watch.add_recursive(path)` in `main.lua`. When something changes it calls `on_file_changed(mode, path, server)`. `mode` is the event: `CREATE`, `WRITE`, `REMOVE`, `RENAME` or `CHMOD`. Repeated events for the same file within 100 ms are ignored.

`add` does not include subfolders, and neither does the default `markdown` folder. `add_recursive` includes all subfolders, including ones created while watching.

Merodi does not rebuild or reload by itself on a change. Do both in the hook.

## Live reload

Start the server with `merodi.watch.http`, then call `reload` after a successful build:

```lua
merodi.watch.http("localhost", "8080")
merodi.watch.add_recursive("src/md")
merodi.watch.add_recursive("src/templates")

merodi.hook("on_file_changed", function(mode, path, server)
	if mode:find("WRITE") and os.execute("merodi build") == 0 then
		server.reload()
	end
end)
```

Run `merodi watch` and open `http://localhost:8080`. The server does not build before it starts, so run `merodi build` once first.

The third argument of the hook has two functions. Call them with a dot, not a colon:

| Function           | What it does                                |
|--------------------|---------------------------------------------|
| `server.reload()`  | Reloads every open page                     |
| `server.open(url)` | Sends every open page to `url`, for example `/about.html` |

Without `merodi.watch.http`, both only print a warning.

{% endraw %}
{% include "foot.md" %}
