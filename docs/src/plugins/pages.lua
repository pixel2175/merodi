-- Every page of the site, in sidebar order.
-- To add a page: create md/<file>.md and add a line here.
--
--   file         name of the Markdown file, without ".md"
--   name         text in the sidebar
--   title        text in the browser tab
--   description  text for search engines

return {
	{
		name = "Start",
		pages = {
			{
				file = "index",
				name = "Overview",
				title = "Merodi - Markdown static site generator",
				description = "Merodi is a Markdown-based static site generator written in Go, with Jinja templates and Lua plugins.",
			},
			{
				file = "install",
				name = "Install",
				title = "Install - Merodi",
				description = "Build and install Merodi from source.",
			},
			{
				file = "quickstart",
				name = "Quick start",
				title = "Quick start - Merodi",
				description = "Create a Merodi project, write a page and build it.",
			},
		},
	},
	{
		name = "Guide",
		pages = {
			{
				file = "project",
				name = "Project and config",
				title = "Project and config - Merodi",
				description = "Project layout and every config.toml setting.",
			},
			{
				file = "markdown",
				name = "Writing pages",
				title = "Writing pages - Merodi",
				description = "Markdown in Merodi: extensions, attributes and static files.",
			},
			{
				file = "templates",
				name = "Templates",
				title = "Templates - Merodi",
				description = "Jinja templates in Merodi and the document, meta, style and script tags.",
			},
			{
				file = "plugins",
				name = "Plugins",
				title = "Plugins - Merodi",
				description = "Extend Merodi with Lua plugins.",
			},
			{
				file = "hooks",
				name = "Build and hooks",
				title = "Build and hooks - Merodi",
				description = "The build pipeline step by step and the hooks you can attach to it.",
			},
		},
	},
	{
		name = "Reference",
		pages = {
			{
				file = "cli",
				name = "Command line",
				title = "Command line - Merodi",
				description = "Every Merodi command and option.",
			},
			{
				file = "api",
				name = "Lua API",
				title = "Lua API - Merodi",
				description = "Reference for every function in the merodi Lua table.",
			},
			{
				file = "cookbook",
				name = "Cookbook",
				title = "Cookbook - Merodi",
				description = "Short, working recipes for common Merodi tasks.",
			},
		},
	},
}
