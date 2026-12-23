-- Entry point for the docs site.
--
--   pages.lua   list of pages: titles, order, descriptions
--   layout.lua  wraps each page in the header, sidebar and footer
--   search.lua  builds the search index
--   meta.lua    the `merodi hook metafile` command

merodi.enable.GFM()            -- tables, strikethrough, autolinks, task lists
merodi.enable.AutoHeadingID()  -- ids on headings
merodi.enable.HTMLAttr()       -- {.class #id} syntax
merodi.enable.DefinitionList()

local paths  = merodi.config.tree
local pages  = require("layout")
local config = require("config")
require("search")(pages)
require("meta")


if merodi.action() == "watch" then
	merodi.watch.http(config.http.host, config.http.port)
	merodi.watch.add_recursive("md")
	merodi.watch.add_recursive("src")
	merodi.watch.http_mount(paths.draft_dest, "/")
	merodi.watch.http_mount("draft/static", "/static")
end

merodi.hook("on_start_watching", function ()
	local url = "http://" .. config.http.host .. ":" .. config.http.port
	merodi.log.info("Start watching on: " .. url)

	if os.execute('xdg-open ' .. url) ~= 0 then
		merodi.log.warn("failed in open the website")
	end
end)

merodi.hook("on_file_changed", function(mode, path, server)
	if mode:find("WRITE") and os.execute("merodi build") == 0 then
		server.reload()
	end
end)
