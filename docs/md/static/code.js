/* Code blocks: syntax highlighting and a copy button. No dependencies. */
(function () {
	var STRING = /"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'/;
	var NUMBER = /\b\d+(?:\.\d+)?\b/;

	var rules = {
		lua: [
			["comment", /--[^\n]*/],
			["string", STRING],
			["keyword", /\b(?:and|break|do|else|elseif|end|false|for|function|if|in|local|nil|not|or|repeat|return|then|true|until|while)\b/],
			["number", NUMBER],
			["func", /\b[A-Za-z_][\w.:]*(?=\()/]
		],
		sh: [
			["comment", /(?:^|\s)#[^\n]*/],
			["string", STRING],
			["func", /\$\w+/],
			["keyword", /(?:^|\s)-{1,2}[A-Za-z][\w-]*/]
		],
		toml: [
			["comment", /#[^\n]*/],
			["string", STRING],
			["tag", /^\s*\[[^\]\n]+\]/m],
			["func", /^\s*[\w.-]+(?=\s*=)/m],
			["number", NUMBER]
		],
		jinja: [
			["comment", /\{#[\s\S]*?#\}/],
			["keyword", /\{%[\s\S]*?%\}/],
			["func", /\{\{[\s\S]*?\}\}/],
			["tag", /^#{1,6} [^\n]*/m]
		],
		html: [
			["comment", /<!--[\s\S]*?-->/],
			["tag", /<\/?[A-Za-z!][^>]*>/],
			["number", /&\w+;/]
		],
		css: [
			["comment", /\/\*[\s\S]*?\*\//],
			["string", STRING],
			["func", /[\w-]+(?=\s*:)/],
			["number", /\b\d+(?:\.\d+)?(?:rem|em|px|vh|%)?/]
		],
		markdown: [
			["tag", /^#{1,6} [^\n]*/m],
			["func", /\{[^}\n]*\}/],
			["string", /`[^`\n]+`/],
			["keyword", /^\s*(?:[-*]|>)(?= )/m]
		]
	};

	function build(list) {
		var src = list.map(function (r) { return "(" + r[1].source + ")"; }).join("|");
		return new RegExp(src, "gm");
	}

	function highlight(code, lang) {
		var list = rules[lang];
		if (!list) return;
		var re = build(list);
		var text = code.textContent;
		var out = document.createDocumentFragment();
		var last = 0;
		var m;
		while ((m = re.exec(text)) !== null) {
			if (m[0] === "") { re.lastIndex++; continue; }
			var i = 1;
			while (m[i] === undefined) i++;
			if (m.index > last) out.appendChild(document.createTextNode(text.slice(last, m.index)));
			var span = document.createElement("span");
			span.className = "tok-" + list[i - 1][0];
			span.textContent = m[0];
			out.appendChild(span);
			last = m.index + m[0].length;
		}
		if (last < text.length) out.appendChild(document.createTextNode(text.slice(last)));
		code.textContent = "";
		code.appendChild(out);
	}

	function copy(text, done) {
		if (navigator.clipboard && window.isSecureContext) {
			navigator.clipboard.writeText(text).then(done, function () { fallback(text, done); });
		} else {
			fallback(text, done);
		}
	}

	function fallback(text, done) {
		var ta = document.createElement("textarea");
		ta.value = text;
		ta.className = "copy-buffer";
		document.body.appendChild(ta);
		ta.select();
		try { document.execCommand("copy"); done(); } catch (e) {}
		document.body.removeChild(ta);
	}

	document.querySelectorAll("pre > code").forEach(function (code) {
		var pre = code.parentNode;
		var lang = (code.className.match(/language-(\w+)/) || [])[1];
		var plain = code.textContent;

		highlight(code, lang);

		var wrap = document.createElement("div");
		wrap.className = "code";
		pre.parentNode.insertBefore(wrap, pre);
		wrap.appendChild(pre);

		var btn = document.createElement("button");
		btn.type = "button";
		btn.className = "copy";
		btn.textContent = "Copy";
		btn.addEventListener("click", function () {
			copy(plain, function () {
				btn.textContent = "Copied";
				setTimeout(function () { btn.textContent = "Copy"; }, 1500);
			});
		});
		wrap.appendChild(btn);
	});
})();
