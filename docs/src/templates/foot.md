{# Bottom of every page: previous/next links, the footer, end of <main>. #}

::: div tight {.pager}
{% if prev_page -%}
[← {{ prev_page.name }}]({{ prev_page.url }}){.prev}
{% endif -%}
{% if next_page -%}
[{{ next_page.name }} →]({{ next_page.url }}){.next}
{% endif -%}
:::

::: footer
Merodi {{ site_version }}, MIT license. This site was built with Merodi on {{ built }}.
:::

::::
:::::
