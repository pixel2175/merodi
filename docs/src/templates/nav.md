{# The sidebar. The list of pages comes from plugins/pages.lua. #}
:::: nav {.side}

[Merodi](index.html)
{.brand}

docs for {{ site_version }}
{.ver}

{% include "search.md" %}

{% for group in groups %}
## {{ group.name }}

{% for page in group.pages %}
- [{{ page.name }}]({{ page.url }}){% if page.url == current %}{.current}{% endif %}
{%- endfor %}
{% endfor %}

[Source on GitHub](https://github.com/pixel2175/merodi)
{.ext}

::::
