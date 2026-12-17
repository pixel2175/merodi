{# Top of every page: <head>, then the sidebar, then the start of <main>. #}
{% document title=page_title lang="en" %}
{% meta name="viewport" content="width=device-width, initial-scale=1" %}
{% meta name="description" content=description %}
{% style "static/style.css" %}
{% script "static/code.js" %}
{% script "search-index.js" %}
{% script "static/search.js" %}
::::: {.page}
{% include "nav.md" %}


:::: main

