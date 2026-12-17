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

local pages = require("layout")
require("search")(pages)
require("meta")
