-- Wraps every Markdown page in the site layout,
-- so the files in md/ contain nothing but their own text.

local groups = require("pages")

-- All pages in one list, to find the previous and next page.
local pages = {}
for _, group in ipairs(groups) do
	for _, page in ipairs(group.pages) do
		page.url = page.file .. ".html"
		pages[#pages + 1] = page
	end
end

local function find(file)
	for i, page in ipairs(pages) do
		if page.file == file then
			return i, page
		end
	end
end

local set = merodi.jinja.set

set("groups", groups)
set("site_version", merodi.config.project.version)
set("built", os.date("%Y-%m-%d"))

-- Give the templates the data of the page that is about to be built.
merodi.hook("before_read", function(source)
	local file = source.mdpath:match("([^/]+)%.md$")
	local i, page = find(file)
	if not page then
		merodi.log.die(file .. ".md is not listed in plugins/pages.lua")
	end

	set("current", page.url)
	set("page_title", page.title)
	set("description", page.description)
	set("prev_page", pages[i - 1] or false)
	set("next_page", pages[i + 1] or false)
end)

-- Put the header above and the footer below.
-- "raw" keeps Jinja from running the examples written in the docs.
merodi.hook("read_md", function(source)
	source.content = table.concat({
		'{% include "head.md" %}',
		"{% raw %}",
		"",
		source.content,
		"",
		"{% endraw %}",
		'{% include "foot.md" %}',
		"",
	}, "\n")
end)

return pages
