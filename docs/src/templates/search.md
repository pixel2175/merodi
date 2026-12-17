{# Search button and popup. Plain HTML: Markdown has no syntax for these. #}
<button type="button" id="search-open" class="search-open">
  <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
    <circle cx="11" cy="11" r="7"/>
    <path d="m20 20-3.5-3.5"/>
  </svg>
  <span>Search</span><kbd></kbd>
</button>
<dialog id="search-dialog" class="search-dialog" aria-label="Search the docs">
  <div class="search-box">
    <div class="search-top">
      <input type="search" id="search" placeholder="Search the docs" autocomplete="off" aria-label="Search the docs">
    </div>
    <ul id="search-results" hidden></ul>
  </div>
</dialog>
