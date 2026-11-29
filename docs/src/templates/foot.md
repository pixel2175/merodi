<div class="pager">
{%- if prev_page %}
<a class="prev" href="{{ prev_page.url }}">&larr; {{ prev_page.title }}</a>
{%- endif %}
{%- if next_page %}
<a class="next" href="{{ next_page.url }}">{{ next_page.title }} &rarr;</a>
{%- endif %}
</div>
<footer>
<p>Merodi {{ site_version }}, MIT license. This site was built with Merodi on {{ built }}.</p>
</footer>
</main>
</div>
