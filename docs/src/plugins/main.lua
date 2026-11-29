-- Plugin entry for the Merodi docs site.

-- Markdown features
merodi.enable.GFM()            -- tables, strikethrough, autolinks, task lists
merodi.enable.AutoHeadingID()  -- ids on headings
merodi.enable.HTMLAttr()       -- {.class #id} after a block
merodi.enable.DefinitionList()

-- Page list. Used by templates/nav.md and for the prev/next links.
local groups = {
	{ name = "Start", pages = {
		{ url = "index.html",      title = "Overview" },
		{ url = "install.html",    title = "Install" },
		{ url = "quickstart.html", title = "Quick start" },
	} },
	{ name = "Guide", pages = {
		{ url = "project.html",    title = "Project and config" },
		{ url = "markdown.html",   title = "Writing pages" },
		{ url = "templates.html",  title = "Templates" },
		{ url = "plugins.html",    title = "Plugins" },
		{ url = "hooks.html",      title = "Build and hooks" },
	} },
	{ name = "Reference", pages = {
		{ url = "cli.html",        title = "Command line" },
		{ url = "api.html",        title = "Lua API" },
		{ url = "cookbook.html",   title = "Cookbook" },
	} },
}

local flat = {}
for _, g in ipairs(groups) do
	for _, p in ipairs(g.pages) do
		flat[#flat + 1] = p
	end
end

merodi.jinja.set("groups", groups)
merodi.jinja.set("site_version", merodi.config.project.version)
merodi.jinja.set("built", os.date("%Y-%m-%d"))

-- Before each page: remember which page this is and its neighbours.
merodi.hook("before_read", function()
	local name = merodi.build.md_path.get():match("([^/]+)%.md$")
	local url = name .. ".html"

	merodi.jinja.set("current", url)
	merodi.jinja.set("prev_page", false)
	merodi.jinja.set("next_page", false)

	for i, p in ipairs(flat) do
		if p.url == url then
			merodi.jinja.set("prev_page", flat[i - 1] or false)
			merodi.jinja.set("next_page", flat[i + 1] or false)
		end
	end
end)
