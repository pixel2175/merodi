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

<br>

![Stars](https://img.shields.io/github/stars/pixel2175/merodi?style=flat-square)
![Commits](https://img.shields.io/github/commit-activity/t/pixel2175/merodi/main?style=flat-square)
![License](https://img.shields.io/github/license/pixel2175/merodi?style=flat-square)
![Language](https://img.shields.io/github/languages/top/pixel2175/merodi?style=flat-square)

::::
