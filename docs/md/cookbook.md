{% set page_title = "Cookbook - Merodi" %}
{% set description = "Short, working recipes for common Merodi tasks." %}
{% include "head.md" %}
{% raw %}

# Cookbook

Small recipes for common tasks. Copy them into `src/plugins/main.lua` and your templates.

## Shared head

Put the repeated tags in a template and include it from every page.

`src/templates/head.md`:

```jinja
{% document title=page_title lang="en" %}
{% meta name="viewport" content="width=device-width, initial-scale=1" %}
{% style "static/style.css" %}
```

A page:

```jinja
{% set page_title = "About" %}
{% include "head.md" %}

# About

Text.
```

## A menu from a Lua list

Keep the page list in one place, `main.lua`:

```lua
merodi.jinja.set("pages", {
	{ url = "index.html", title = "Home" },
	{ url = "about.html", title = "About" },
})

merodi.hook("before_read", function(page)
	local name = page.mdpath:match("([^/]+)%.md$")
	merodi.jinja.set("current", name .. ".html")
end)
```

`src/templates/menu.md` is a plain Markdown list. The current page is bold instead of a link:

```jinja
{%- for p in pages %}
{% if p.url == current %}- **{{ p.title }}**{% else %}- [{{ p.title }}]({{ p.url }}){% endif %}
{%- endfor %}
```

Add `{% include "menu.md" %}` where the menu should appear. The `-` in `{%-` removes the blank lines the loop would leave, so the list stays one tight list.

## Add a charset meta tag

The `meta` tag writes only `name` and `content`, so it cannot make `<meta charset>`. Add it to the finished page instead:

```lua
merodi.hook("doc_content", function(page)
	page.content = page.content:gsub("<head>", '<head>\n<meta charset="utf-8">', 1)
end)
```

## Skip drafts in a release build

Keep unfinished pages in `src/md/drafts/`. They build in draft mode and are skipped in release mode:

```lua
merodi.hook("before_read", function(page)
	if merodi.build_mode() == "release" and page.mdpath:find("/drafts/", 1, true) then
		merodi.abort()
	end
end)
```

## Put the build date in a page

```lua
merodi.jinja.set("built", os.date("%Y-%m-%d"))
```

```jinja
Built on {{ built }}.
```

## Rebuild and reload when files change

`watch` calls your hook, you run the build and reload the browser:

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

Run `merodi build` once, then `merodi watch`, and open `http://localhost:8080`. See [Live reload](hooks.html#live-reload).

## Serve a folder without copying it

Serve `assets/` at `/assets/` while you work, and reload when it changes:

```lua
merodi.watch.http_mount("assets", "/assets")
merodi.watch.add_recursive("assets")
```

Add these to the recipe above. The mount only applies to the live reload server, so copy the folder yourself when you deploy.

## Deploy with your own command

```lua
merodi.hook("deploy", function(target)
	if not target then
		merodi.log.die("usage: merodi hook deploy user@host:/path/")
	end
	os.execute("rsync -av --delete build/release/ " .. target)
end)
```

```sh
merodi build --release
merodi hook deploy me@example.com:/var/www/site/
```

## Write a page to another file name

```lua
merodi.hook("before_write", function(page)
	page.htmlpath = page.htmlpath:gsub("%.html$", ".htm")
end)
```

## Convert Markdown inside Lua

```lua
merodi.enable.GFM()
local html = merodi.compile.mdtohtml("| a | b |\n|---|---|\n| 1 | 2 |")
merodi.log.info(html)
```

{% endraw %}
{% include "foot.md" %}
