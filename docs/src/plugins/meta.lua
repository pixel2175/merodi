-- `merodi hook metafile [file]`
--
-- Reads md/api.md and md/hooks.md and writes a lua-language-server
-- meta file for the Merodi API.

-- The docs don't state types, so they are listed here.
local param_types = {
	name = "string", fn = "function", key = "string",
	value = "string|number|boolean|table|function|nil", text = "string",
	markdown = "string", path = "string", dir = "string", host = "string",
	port = "string", route = "string", percent = "integer", url = "string",
}

local return_types = {
	["merodi.action"] = '"build"|"watch"|"hook"',
	["merodi.build_mode"] = '"Draft"|"release"',
	["merodi.jinja.get"] = "any",
	["merodi.compile.convert"] = "string html",
	["merodi.compile.mdtohtml"] = "string html",
}

-- The class of the `page` argument of each hook, parents first.
local page_classes = {
	{ name = "SourcePage", hooks = { "before_read" } },
	{ name = "RawPage", parent = "SourcePage", hooks = { "read_md" } },
	{ name = "Page", parent = "RawPage", hooks = { "apply_doc_jinja", "doc_content", "before_write" } },
	{ name = "WrittenPage", parent = "SourcePage", hooks = { "after_write" } },
}

local class_of_hook, parent_of = {}, {}
for _, class in ipairs(page_classes) do
	parent_of[class.name] = class.parent
	for _, hook in ipairs(class.hooks) do
		class_of_hook[hook] = class.name
	end
end

---------------------------------------------------------------- helpers

local function read_doc(name)
	local file = assert(io.open(merodi.config.tree.markdown .. "/" .. name))
	local content = file:read("*a")
	file:close()
	return content
end

-- Removes links and backticks: "see [`x`](y)" -> "see x"
local function plain(text)
	return (text:gsub("%[(.-)%]%(.-%)", "%1"):gsub("`", ""))
end

local function table_cells(row)
	local cells = {}
	for cell in row:gmatch("([^|]*)|") do
		cells[#cells + 1] = cell:match("^%s*(.-)%s*$")
	end
	table.remove(cells, 1)
	return cells
end

-- 'host, port' -> { "host", "port" }.
-- nil if it is an example call with real values, like '200'.
local function parse_args(text)
	local args = {}
	for part in text:gmatch("[^,]+") do
		local arg = part:match("^%s*(.-)%s*$")
		arg = arg:match('^"([%a_][%w_]*)"$') or arg:match("^([%a_][%w_]*)$")
		if not arg or arg == "nil" then
			return nil
		end
		args[#args + 1] = arg
	end
	return args
end

-- Splits Markdown into lines. A paragraph written over several
-- lines comes back as one line.
local function logical_lines(markdown)
	local lines, fenced, in_paragraph = {}, false, false
	for line in (markdown .. "\n"):gmatch("([^\n]*)\n") do
		local is_fence = line:find("^```") ~= nil
		local is_text = not fenced and not is_fence
			and line ~= "" and not line:find("^[#|>%-%s{]")

		if is_text and in_paragraph then
			lines[#lines] = lines[#lines] .. " " .. line
		else
			lines[#lines + 1] = line
		end

		if is_fence then fenced = not fenced end
		in_paragraph = is_text
	end
	return lines
end

---------------------------------------------------------------- reading the docs

-- Rows of the "All hooks" table in hooks.md.
local function read_hooks(markdown)
	local hooks, in_section = {}, false
	for _, line in ipairs(logical_lines(markdown)) do
		if line:find("^## ") then
			in_section = line == "## All hooks"
		elseif in_section and line:find("^| `") then
			local cells = table_cells(line)
			hooks[#hooks + 1] = {
				name = cells[1]:match("`(.-)`"),
				when = plain(cells[2]),
				args = cells[3],
			}
		end
	end
	return hooks
end

-- Functions, config fields and descriptions from api.md.
local function read_api(markdown)
	local api = { order = {}, args = {}, docs = {}, fields = {} }

	local function add(name, args)
		if not args then return end
		if not api.args[name] then
			api.order[#api.order + 1] = name
		end
		if not api.args[name] or #api.args[name] < #args then
			api.args[name] = args
		end
	end

	local section, fenced = nil, false
	for _, line in ipairs(logical_lines(markdown)) do
		if line:find("^```") then fenced = not fenced end
		section = not fenced and line:match("^## (merodi%.[%w_.]+)$") or section

		-- merodi.some.function(a, b)
		for name, args in line:gmatch("(merodi%.[%w_.]+)%(([^()]*)") do
			add(name, parse_args(args))
		end

		if section then
			-- - `name(args)` description
			local fn, args, description = line:match("^%- `([%w_]+)%((.-)%)` (.+)$")
			if fn then
				add(section .. "." .. fn, parse_args(args))
				api.docs[section .. "." .. fn] = plain(description)
			end

			-- `name(args)` description, or `name` description
			local called, rest = line:match("^`([%l_]+)%(.-%)` (.+)$")
			if not called then
				called, rest = line:match("^`([%l_]+)` (.+)$")
			end
			if called and not api.docs[section .. "." .. called] then
				api.docs[section .. "." .. called] = plain(rest)
			end

			-- | `merodi.x.y` | description |
			local name, value = line:match("^|%s*`(merodi%.[^`]+)`%s*|%s*(.-)%s*|")
			if name then
				api.docs[name:match("^[%w_.]+")] = plain(value)
				if section == "merodi.config" then
					api.fields[#api.fields + 1] = { name = name, doc = plain(value) }
				end
			end

			-- The first sentence-like line of a section describes it.
			if not fenced and not api.docs[section] and line:find("^[%u`]")
				and not line:find("^```") then
				api.docs[section] = plain(line)
			end

			-- merodi.enable lists its names as `GFM`, `Table`, ...
			if section == "merodi.enable" and line:find("^`%u") then
				for option in line:gmatch("`(%u%w*)`") do
					add("merodi.enable." .. option, {})
				end
			end

			-- merodi.disable lists its names in a table.
			if section == "merodi.disable" then
				local filter, element = line:match("^|%s*`(%u%w*)`%s*|%s*(.-)%s*|")
				if filter then
					add("merodi.disable." .. filter, {})
					api.docs["merodi.disable." .. filter] =
						"Keep any attribute on " .. plain(element)
				end
			end
		end
	end
	return api
end

---------------------------------------------------------------- writing the file

local function write_server(out, markdown)
	out("---@class merodi.Server")
	local pattern = "|%s*`server%.([%w_]+)%((.-)%)`%s*|%s*(.-)%s*|"
	for fn, args, description in markdown:gmatch(pattern) do
		local params = {}
		for _, arg in ipairs(parse_args(args) or {}) do
			params[#params + 1] = arg .. ": " .. (param_types[arg] or "any")
		end
		out(("---@field %s fun(%s) # %s"):format(
			fn, table.concat(params, ", "), plain(description)))
	end
	out()
end

local function write_aliases(out, markdown, hooks)
	local events = markdown:match("`mode` is the event: ([^\n]-)%.")
	out("---@alias merodi.FileEvent string # " .. (events:gsub("`(%u+)`", '"%1"')))
	out()
	out("---@alias merodi.HookName")
	for _, hook in ipairs(hooks) do
		if hook.name then
			out(('---| "%s" # %s'):format(hook.name, hook.when))
		end
	end
	out()
end

local function write_page_classes(out, hooks)
	local by_name, written = {}, {}
	for _, hook in ipairs(hooks) do
		if hook.name then by_name[hook.name] = hook end
	end

	for _, class in ipairs(page_classes) do
		local header = "---@class merodi." .. class.name
		if class.parent then
			header = header .. " : merodi." .. class.parent
		end
		out(header)

		-- Skip the fields that the parent classes already have.
		local inherited, parent = {}, class.parent
		while parent do
			for field in pairs(written[parent]) do inherited[field] = true end
			parent = parent_of[parent]
		end

		written[class.name] = {}
		local args = by_name[class.hooks[1]].args
		for field in args:match(":(.*)"):gmatch("`(.-)`") do
			if not inherited[field] then
				out("---@field " .. field .. " string")
				written[class.name][field] = true
			end
		end
		out()
	end
end

local function hook_signature(hook)
	if class_of_hook[hook.name] then
		return "page: merodi." .. class_of_hook[hook.name]
	end
	if hook.args == "none" then
		return ""
	end
	local kinds = { server = "merodi.Server", mode = "merodi.FileEvent" }
	local params = {}
	for arg in hook.args:gmatch("`(.-)`") do
		params[#params + 1] = arg .. ": " .. (kinds[arg] or "string")
	end
	return table.concat(params, ", ")
end

local function write_api(out, api, hooks)
	out("merodi = {}")

	-- Declares "merodi.jinja = {}" and the like, once each.
	local declared = { merodi = true }
	local function declare_parents(name)
		local path = "merodi"
		for part in name:sub(8):gmatch("([%w_]+)%.") do
			path = path .. "." .. part
			if not declared[path] then
				declared[path] = true
				out()
				if api.docs[path] then out("--- " .. api.docs[path]) end
				out(path .. " = {}")
			end
		end
	end

	for _, field in ipairs(api.fields) do
		declare_parents(field.name)
		out("--- " .. field.doc)
		out(field.name .. ' = ""')
	end

	for _, name in ipairs(api.order) do
		declare_parents(name)
		out()
		if api.docs[name] then out("--- " .. api.docs[name]) end

		if name == "merodi.hook" then
			for _, hook in ipairs(hooks) do
				if hook.name then out(('---@overload fun(name: "%s", fn: fun(%s)) # %s'):format(
					hook.name, hook_signature(hook), hook.when)) end
			end
		end

		local args = api.args[name]
		for _, arg in ipairs(args) do
			local kind = param_types[arg] or "any"
			if name == "merodi.hook" and arg == "name" then
				kind = "merodi.HookName|string"
			end
			out("---@param " .. arg .. " " .. kind)
		end
		if return_types[name] then
			out("---@return " .. return_types[name])
		end
		out(("function %s(%s) end"):format(name, table.concat(args, ", ")))
	end
end

local function read_enable_docs(api, markdown)
	for name, description in markdown:gmatch("|%s*`merodi%.enable%.(%w+)%(%)`%s*|%s*(.-)%s*|") do
		api.docs["merodi.enable." .. name] = plain(description)
	end
	for _, name in ipairs(api.order) do
		local option = name:match("^merodi%.enable%.(%w+)$")
		if option and not api.docs[name] then
			api.docs[name] = "Core " .. option .. " parser. Already active by default."
		end
	end
end

local function generate(path)
	local hooks_md = read_doc("hooks.md")
	local hooks = read_hooks(hooks_md)
	local api = read_api(read_doc("api.md"))
	read_enable_docs(api, read_doc("markdown.md"))

	local lines = {}
	local function out(line)
		lines[#lines + 1] = line or ""
	end

	out("---@meta _")
	out("-- Generated by `merodi hook metafile` from the docs. Do not edit.")
	out()
	write_aliases(out, hooks_md, hooks)
	write_server(out, hooks_md)
	write_page_classes(out, hooks)
	write_api(out, api, hooks)

	local file = assert(io.open(path, "w"))
	file:write(table.concat(lines, "\n"), "\n")
	file:close()
	merodi.log.info(("wrote %s (%d functions, %d hook entries)"):format(path, #api.order, #hooks))
end

merodi.hook("metafile", function(path)
	generate(path or "merodi.meta.lua")
end)
