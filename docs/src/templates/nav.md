<nav class="side">
<p class="brand"><a href="index.html">Merodi</a></p>
<p class="ver">docs for {{ site_version }}</p>
{%- for g in groups %}
<h2>{{ g.name }}</h2>
<ul>
{%- for p in g.pages %}
<li><a href="{{ p.url }}"{% if p.url == current %} class="current"{% endif %}>{{ p.title }}</a></li>
{%- endfor %}
</ul>
{%- endfor %}
<p class="ext"><a href="https://github.com/pixel2175/merodi">Source on GitHub</a></p>
</nav>
