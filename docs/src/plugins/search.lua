-- Builds search-index.js: one entry per heading, with the text under it.

-- "<p>a &amp; <b>b</b></p>"  ->  "a & b"
local function to_text(html)
	local text = html:gsub("<[^>]*>", " ")
	text = text:gsub("&lt;", "<"):gsub("&gt;", ">"):gsub("&quot;", '"')
	text = text:gsub("&#39;", "'"):gsub("&amp;", "&")
	text = text:gsub("%s+", " ")
	return (text:match("^%s*(.-)%s*$"))
end

local function to_json(value)
	local escaped = value:gsub('[%c"\\]', function(char)
		return string.format("\\u%04x", char:byte())
	end)
	return '"' .. escaped .. '"'
end

-- The part of the page worth searching: no sidebar, no footer.
local function content_of(html)
	local main = html:match("<main>(.*)") or html
	local pager = main:find('<div%s+class="[^"]*pager[^"]*"')
	return pager and main:sub(1, pager - 1) or main
end

local function find_headings(html)
	local headings, from = {}, 1
	while true do
		local first, last, level, id, title =
			html:find('<h([123]) id="([^"]+)"[^>]*>(.-)</h%1>', from)
		if not first then
			return headings
		end
		headings[#headings + 1] = {
			first = first, last = last,
			level = level, id = id, title = to_text(title),
		}
		from = last + 1
	end
end

local function index_page(html, page)
	local body = content_of(html)
	local headings = find_headings(body)
	local entries = {}

	for i, heading in ipairs(headings) do
		local next_heading = headings[i + 1]
		local stop = next_heading and next_heading.first - 1 or #body

		local url = page.url
		if heading.level ~= "1" then
			url = url .. "#" .. heading.id
		end

		entries[#entries + 1] = string.format(
			'{"page":%s,"heading":%s,"url":%s,"text":%s}',
			to_json(page.name),
			to_json(heading.title),
			to_json(url),
			to_json(to_text(body:sub(heading.last + 1, stop)))
		)
	end
	return entries
end

local function read_file(path)
	local file = assert(io.open(path))
	local content = file:read("*a")
	file:close()
	return content
end

local function write_index(path, pages, indexed)
	local all = {}
	for _, page in ipairs(pages) do
		for _, entry in ipairs(indexed[page.url] or {}) do
			all[#all + 1] = entry
		end
	end

	local file = assert(io.open(path, "w"))
	file:write("window.SEARCH_INDEX = [\n", table.concat(all, ",\n"), "\n];\n")
	file:close()
end

return function(pages)
	local by_url, indexed = {}, {}
	for _, page in ipairs(pages) do
		by_url[page.url] = page
	end

	merodi.hook("after_write", function(written)
		local dir, url = written.htmlpath:match("^(.*)/([^/]+)$")
		local page = by_url[url]
		if page then
			indexed[url] = index_page(read_file(written.htmlpath), page)
			write_index(dir .. "/search-index.js", pages, indexed)
		end
	end)
end
