// The search popup. The data comes from search-index.js.

(function () {
	var MAX_RESULTS = 8;

	function score(entry, words) {
		var heading = entry.heading.toLowerCase();
		var page = entry.page.toLowerCase();
		var text = entry.text.toLowerCase();
		var total = 0;

		for (var i = 0; i < words.length; i++) {
			var points = 0;
			if (heading.includes(words[i])) points += 10;
			if (page.includes(words[i])) points += 3;
			if (text.includes(words[i])) points += 1;
			if (points === 0) return 0; // every word has to match
			total += points;
		}
		return total;
	}

	function search(query) {
		var words = query.toLowerCase().split(/\s+/).filter(Boolean);
		if (!words.length) return [];

		return (window.SEARCH_INDEX || [])
			.map(function (entry) {
				return { entry: entry, score: score(entry, words) };
			})
			.filter(function (hit) { return hit.score > 0; })
			.sort(function (a, b) { return b.score - a.score; })
			.slice(0, MAX_RESULTS)
			.map(function (hit) { return hit.entry; });
	}

	function snippet(entry, query) {
		var firstWord = query.toLowerCase().trim().split(/\s+/)[0];
		var start = Math.max(0, entry.text.toLowerCase().indexOf(firstWord) - 30);
		return entry.page + " · " + entry.text.substr(start, 90);
	}

	function init() {
		var dialog = document.getElementById("search-dialog");
		var input = document.getElementById("search");
		var list = document.getElementById("search-results");
		var button = document.getElementById("search-open");
		if (!dialog || !input || !list || !button) return;

		var active = 0;

		function open() {
			if (dialog.open) return;
			dialog.showModal();
			input.focus();
		}

		function highlight() {
			list.querySelectorAll("a").forEach(function (link, i) {
				link.classList.toggle("active", i === active);
				if (i === active) link.scrollIntoView({ block: "nearest" });
			});
		}

		function resultItem(entry) {
			var item = document.createElement("li");
			var link = document.createElement("a");
			var details = document.createElement("small");

			link.href = entry.url;
			link.textContent = entry.heading;
			link.addEventListener("click", function () { dialog.close(); });
			details.textContent = snippet(entry, input.value);

			link.appendChild(details);
			item.appendChild(link);
			return item;
		}

		function emptyItem() {
			var item = document.createElement("li");
			item.className = "empty";
			item.textContent = "No results";
			return item;
		}

		function render() {
			list.textContent = "";
			list.hidden = !input.value.trim();
			if (list.hidden) return;

			var results = search(input.value);
			if (!results.length) list.appendChild(emptyItem());
			results.forEach(function (entry) {
				list.appendChild(resultItem(entry));
			});

			active = 0;
			highlight();
		}

		function move(step) {
			var count = list.querySelectorAll("a").length;
			if (!count) return;
			active = (active + step + count) % count;
			highlight();
		}

		function isOutside(event) {
			var box = dialog.getBoundingClientRect();
			return event.clientX < box.left || event.clientX > box.right ||
				event.clientY < box.top || event.clientY > box.bottom;
		}

		button.addEventListener("click", open);
		input.addEventListener("input", render);

		dialog.addEventListener("click", function (event) {
			if (event.target === dialog && isOutside(event)) dialog.close();
		});

		dialog.addEventListener("close", function () {
			input.value = "";
			render();
		});

		input.addEventListener("keydown", function (event) {
			if (event.key === "Escape") {
				event.preventDefault();
				dialog.close();
			} else if (event.key === "ArrowDown") {
				event.preventDefault();
				move(1);
			} else if (event.key === "ArrowUp") {
				event.preventDefault();
				move(-1);
			} else if (event.key === "Enter") {
				var links = list.querySelectorAll("a");
				if (links[active]) links[active].click();
			}
		});

		document.addEventListener("keydown", function (event) {
			var typing = /INPUT|TEXTAREA/.test(document.activeElement.tagName);
			if (event.key === "/" && !typing) {
				event.preventDefault();
				open();
			}
		});
	}

	if (document.readyState === "loading") {
		document.addEventListener("DOMContentLoaded", init);
	} else {
		init();
	}
})();
