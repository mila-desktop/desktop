<script lang="ts">
  import { tick } from 'svelte';
  import { cubicOut } from 'svelte/easing';
  import {
    getCachedHomeFeeds,
    searchGroupedAnime,
    type SearchGroupItem
  } from '../../api/anime';
  import { closeSearch, collapseSearch, search } from '../../app/search.svelte';
  import { openWatch } from '../../app/player.svelte';

  let inputEl = $state<HTMLInputElement | null>(null);
  let resultsEl = $state<HTMLDivElement | null>(null);

  let results = $state<SearchGroupItem[]>([]);
  let loading = $state<boolean>(false);
  let hasSearched = $state<boolean>(false);
  let selectedIndex = $state<number>(-1);
  let brokenPosters = $state<Record<string, boolean>>({});

  let debounceTimer: ReturnType<typeof setTimeout> | null = null;
  let activeAbort: AbortController | null = null;

  const isExpanded = $derived(search.open && search.expanded);
  const isIdle = $derived(search.query.trim().length === 0);

  const popularFallback = $derived.by((): SearchGroupItem[] => {
    const feeds = getCachedHomeFeeds();
    if (!feeds) return [];
    const seen = new Set<string>();
    const out: SearchGroupItem[] = [];
    for (const item of [...feeds.recommendations, ...feeds.releases]) {
      if (out.length >= 24) break;
      const key = item.shikiId ? `s:${item.shikiId}` : item.id;
      if (seen.has(key) || !item.poster) continue;
      seen.add(key);
      out.push({
        id: item.id,
        title: item.title,
        score: item.score,
        poster: item.poster,
        shikiId: item.shikiId,
        releaseAlias: item.releaseAlias,
        searchQueries: item.searchQueries ?? [item.title],
        seasonCount: 1,
        genres: item.tags
      });
    }
    return out;
  });

  const displayItems = $derived(isIdle ? popularFallback : results);

  function curtainTransition(_node: HTMLElement, params?: { duration?: number }) {
    const duration = params?.duration ?? 320;
    return {
      duration,
      easing: cubicOut,
      css: (t: number) => {
        const y = (1 - t) * -12;
        const scale = 0.994 + t * 0.006;
        return `opacity: ${t}; transform: translate3d(0, ${y}px, 0) scale(${scale});`;
      }
    };
  }

  function extractSubtitle(item: SearchGroupItem): string {
    if (item.seasonCount && item.seasonCount > 1) {
      return `${item.seasonCount} seasons`;
    }
    if (item.episodesTotal && item.episodesTotal > 0) {
      return `${item.episodesTotal} ep`;
    }
    if (item.year) return String(item.year);
    const epOrSeason = (item.genres ?? []).find((tag) =>
      /^(ep\s|season\b|\d+\s*(ep|season|сез|эп))/i.test(tag.trim())
    );
    if (epOrSeason) return epOrSeason;
    const yearTag = (item.genres ?? []).find((tag) => /^(19|20)\d{2}$/.test(tag.trim()));
    if (yearTag) return yearTag;
    if (item.score && item.score > 0) return `★ ${item.score.toFixed(1)}`;
    return '';
  }

  function extractGenres(item: SearchGroupItem, subtitle: string): string[] {
    return (item.genres ?? [])
      .filter((tag) => {
        const clean = tag.trim();
        if (!clean || clean === subtitle) return false;
        if (/^(ep\s|\d+\s*(ep|сез|эп)|19\d{2}$|20\d{2}$)/i.test(clean)) return false;
        return true;
      })
      .slice(0, 2);
  }

  async function runSearch() {
    if (activeAbort) {
      activeAbort.abort();
      activeAbort = null;
    }

    const q = search.query.trim();
    if (q.length === 0) {
      results = [];
      loading = false;
      hasSearched = false;
      selectedIndex = -1;
      return;
    }

    const controller = new AbortController();
    activeAbort = controller;
    loading = true;

    try {
      const found = await searchGroupedAnime(q, { signal: controller.signal });
      if (controller.signal.aborted) return;
      results = found;
      hasSearched = true;
      selectedIndex = -1;
      if (resultsEl) resultsEl.scrollTop = 0;
    } catch {
      if (!controller.signal.aborted) {
        results = [];
        hasSearched = true;
      }
    } finally {
      if (activeAbort === controller) {
        loading = false;
        activeAbort = null;
      }
    }
  }

  function openResult(item: SearchGroupItem) {
    closeSearch();
    void openWatch(
      {
        title: item.title,
        shikiId: item.shikiId && item.shikiId > 0 ? item.shikiId : undefined,
        releaseAlias: item.releaseAlias,
        searchQueries: item.searchQueries
      },
      { targetPage: 'anime', autoPlay: false }
    );
  }

  function handleKeydown(e: KeyboardEvent) {
    if (!isExpanded) return;

    if (e.key === 'Escape') {
      e.preventDefault();
      closeSearch();
      return;
    }

    const total = displayItems.length;
    if (total === 0) return;

    const active = document.activeElement;
    if (e.key === 'ArrowDown' || e.key === 'ArrowRight') {
      if (inputEl && active === inputEl && e.key === 'ArrowRight' && inputEl.selectionStart !== inputEl.value.length) {
        return;
      }
      e.preventDefault();
      selectedIndex = selectedIndex < 0 ? 0 : Math.min(total - 1, selectedIndex + 1);
      scrollSelectedIntoView();
    } else if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') {
      if (inputEl && active === inputEl && e.key === 'ArrowLeft' && inputEl.selectionStart !== 0) {
        return;
      }
      e.preventDefault();
      selectedIndex = selectedIndex <= 0 ? 0 : selectedIndex - 1;
      scrollSelectedIntoView();
    } else if (e.key === 'Enter') {
      const target = selectedIndex >= 0 ? displayItems[selectedIndex] : displayItems[0];
      if (target) {
        e.preventDefault();
        openResult(target);
      }
    }
  }

  function scrollSelectedIntoView() {
    if (!resultsEl || selectedIndex < 0) return;
    const card = resultsEl.querySelector<HTMLElement>(`[data-search-idx="${selectedIndex}"]`);
    card?.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
  }

  $effect(() => {
    if (!isExpanded) {
      if (activeAbort) {
        activeAbort.abort();
        activeAbort = null;
      }
      if (debounceTimer) {
        clearTimeout(debounceTimer);
        debounceTimer = null;
      }
      return;
    }

    void tick().then(() => {
      inputEl?.focus();
      const len = inputEl?.value.length ?? 0;
      inputEl?.setSelectionRange(len, len);
    });
  });

  $effect(() => {
    if (!isExpanded) return;
    const q = search.query;
    void q;

    if (debounceTimer) clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => {
      void runSearch();
    }, 200);

    return () => {
      if (debounceTimer) {
        clearTimeout(debounceTimer);
        debounceTimer = null;
      }
    };
  });
</script>

<svelte:window onkeydown={handleKeydown} />

{#if isExpanded}
  <div
    class="search-curtain"
    role="dialog"
    aria-modal="true"
    aria-label="Search anime"
    in:curtainTransition={{ duration: 320 }}
    out:curtainTransition={{ duration: 240 }}
  >
    <div class="search-loader" class:is-active={loading} aria-hidden="true"></div>

    <div class="search-topbar">
      <div class="search-input-wrap">
        <svg class="search-lead-icon" viewBox="0 0 24 24" aria-hidden="true">
          <path
            fill="currentColor"
            d="M15.5 14h-.79l-.28-.27A6.471 6.471 0 0 0 16 9.5 6.5 6.5 0 1 0 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"
          />
        </svg>

        <input
          bind:this={inputEl}
          bind:value={search.query}
          class="search-input"
          type="text"
          spellcheck="false"
          autocomplete="off"
          placeholder="Search..."
          aria-label="Search query"
        />
      </div>

      <div class="search-topbar-actions">
        <button
          type="button"
          class="search-icon-btn"
          title="Collapse to header"
          aria-label="Collapse to header"
          onclick={() => collapseSearch()}
        >
          <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true">
            <path
              fill="currentColor"
              d="M5 16h3v3h2v-5H5v2zm3-8H5v2h5V5H8v3zm6 11h2v-3h3v-2h-5v5zm2-11V5h-2v5h5V8h-3z"
            />
          </svg>
        </button>

        <button
          type="button"
          class="search-icon-btn"
          title="Close"
          aria-label="Close search"
          onclick={() => closeSearch()}
        >
          <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
            <path
              fill="currentColor"
              d="M19 6.41 17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"
            />
          </svg>
        </button>
      </div>
    </div>

    <div class="results-canvas" bind:this={resultsEl}>
      {#if !isIdle && hasSearched && !loading && results.length === 0}
        <div class="empty-state">
          <div class="empty-title">Nothing found</div>
        </div>
      {:else}
        <div class="results-grid" class:is-refreshing={loading && displayItems.length > 0}>
          {#each displayItems as item, idx (item.id)}
            {@const subtitle = extractSubtitle(item)}
            {@const genres = extractGenres(item, subtitle)}
            <button
              type="button"
              class="mylist-card"
              class:is-selected={selectedIndex === idx}
              data-search-idx={idx}
              aria-label={item.title}
              onclick={() => openResult(item)}
            >
              {#if item.poster && !brokenPosters[item.id]}
                <img
                  src={item.poster}
                  alt={item.title}
                  class="mylist-card-img"
                  style={item.posterPosition ? `object-position: ${item.posterPosition};` : undefined}
                  loading="lazy"
                  decoding="async"
                  onerror={() => {
                    brokenPosters = { ...brokenPosters, [item.id]: true };
                  }}
                />
              {/if}

              <div class="mylist-card-scrim" aria-hidden="true"></div>

              <div class="mylist-card-info">
                <div class="mylist-card-name">{item.title}</div>
                {#if subtitle}
                  <div class="mylist-card-sub">{subtitle}</div>
                {/if}
                {#if genres.length > 0}
                  <div class="mylist-card-genres">
                    <span>{genres[0]}</span>
                    {#if genres[1]}
                      <span class="mylist-genre-dot" aria-hidden="true"></span>
                      <span>{genres[1]}</span>
                    {/if}
                  </div>
                {/if}
              </div>
            </button>
          {/each}
        </div>
      {/if}
    </div>
  </div>
{/if}

<style>
  .search-curtain {
    position: fixed;
    inset: 0;
    z-index: 900;
    background: #040404;
    display: flex;
    flex-direction: column;
    font-family: 'SF Pro', sans-serif;
    color: #ffffff;
    border-radius: 0;
    transform-origin: top center;
    will-change: opacity, transform;
    -webkit-app-region: no-drag;
    --wails-draggable: no-drag;
  }

  .search-loader {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 1px;
    z-index: 20;
    overflow: hidden;
    opacity: 0;
    pointer-events: none;
    transition: opacity 200ms ease;
  }

  .search-loader.is-active {
    opacity: 1;
  }

  .search-loader::after {
    content: '';
    position: absolute;
    inset: 0;
    width: 32%;
    background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.85), transparent);
    animation: search-loader-sweep 950ms cubic-bezier(0.4, 0, 0.2, 1) infinite;
  }

  @keyframes search-loader-sweep {
    from {
      transform: translate3d(-110%, 0, 0);
    }
    to {
      transform: translate3d(340%, 0, 0);
    }
  }

  .search-topbar {
    flex: 0 0 auto;
    height: clamp(54px, 3.8vw, 66px);
    padding: 0 clamp(16px, 1.5vw, 24px);
    background: transparent;
    border: none;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    box-sizing: border-box;
  }

  .search-input-wrap {
    flex: 1 1 auto;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .search-lead-icon {
    width: 20px;
    height: 20px;
    flex: 0 0 auto;
    color: rgba(255, 255, 255, 0.42);
  }

  .search-input {
    flex: 1 1 auto;
    min-width: 0;
    background: transparent;
    border: none;
    outline: none;
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
    font-size: clamp(18px, 1.55vw, 24px);
    font-weight: 500;
    letter-spacing: -0.02em;
    line-height: 1.2;
    padding: 0;
    caret-color: #ffffff;
  }

  .search-input::placeholder {
    color: rgba(255, 255, 255, 0.24);
    font-weight: 400;
  }

  .search-topbar-actions {
    flex: 0 0 auto;
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .search-icon-btn {
    flex: 0 0 auto;
    width: 28px;
    height: 28px;
    padding: 0;
    border: none;
    border-radius: 0;
    background: transparent;
    color: rgba(255, 255, 255, 0.48);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: color 220ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .search-icon-btn:hover {
    color: #ffffff;
  }

  .results-canvas {
    flex: 1 1 auto;
    min-height: 0;
    overflow-y: auto;
    scrollbar-width: none;
    padding: 0;
    box-sizing: border-box;
  }

  .results-canvas::-webkit-scrollbar {
    display: none;
  }

  .results-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(clamp(185px, 15.8vw, 275px), 1fr));
    gap: 0;
    transition: opacity 220ms ease;
  }

  .results-grid.is-refreshing {
    opacity: 0.55;
  }

  .mylist-card {
    position: relative;
    display: block;
    width: 100%;
    aspect-ratio: 319 / 532;
    border: none;
    border-radius: 0;
    padding: 0;
    margin: 0;
    background: #040404;
    overflow: hidden;
    isolation: isolate;
    transform: translateZ(0);
    cursor: pointer;
    text-align: left;
  }

  .mylist-card-img {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .mylist-card-scrim {
    position: absolute;
    inset: -4px;
    z-index: 1;
    background: linear-gradient(
      180deg,
      rgba(0, 0, 0, 0) 40%,
      rgba(4, 4, 4, 0.76) 76%,
      rgba(4, 4, 4, 1) 94%
    );
    opacity: 0;
    transition: opacity 380ms cubic-bezier(0.22, 1, 0.36, 1);
    pointer-events: none;
  }

  .mylist-card-info {
    position: absolute;
    z-index: 2;
    left: clamp(10px, 0.7vw, 14px);
    right: clamp(10px, 0.7vw, 14px);
    bottom: clamp(12px, 0.95vw, 18px);
    display: flex;
    flex-direction: column;
    gap: clamp(3px, 0.25vw, 5px);
    opacity: 0;
    transform: translateY(8px);
    transition:
      opacity 360ms cubic-bezier(0.22, 1, 0.36, 1),
      transform 400ms cubic-bezier(0.22, 1, 0.36, 1);
    pointer-events: none;
  }

  .mylist-card:hover .mylist-card-scrim,
  .mylist-card:focus-visible .mylist-card-scrim,
  .mylist-card.is-selected .mylist-card-scrim {
    opacity: 1;
  }

  .mylist-card:hover .mylist-card-info,
  .mylist-card:focus-visible .mylist-card-info,
  .mylist-card.is-selected .mylist-card-info {
    opacity: 1;
    transform: translateY(0);
  }

  .mylist-card-name {
    color: rgba(255, 255, 255, 1);
    font-family: 'SF Pro', sans-serif;
    font-weight: 500;
    font-size: clamp(15px, 1.35vw, 26px);
    line-height: 1.15;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .mylist-card-sub {
    color: rgba(255, 255, 255, 0.7);
    font-family: 'SF Pro', sans-serif;
    font-weight: 400;
    font-size: clamp(11.5px, 0.95vw, 18px);
    line-height: 1.2;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .mylist-card-genres {
    display: flex;
    align-items: center;
    gap: clamp(5px, 0.45vw, 8px);
    color: rgba(255, 255, 255, 0.7);
    font-family: 'SF Pro', sans-serif;
    font-weight: 400;
    font-size: clamp(11.5px, 0.95vw, 18px);
    line-height: 1.2;
    white-space: nowrap;
    overflow: hidden;
  }

  .mylist-genre-dot {
    width: 4px;
    height: 4px;
    background: rgba(255, 255, 255, 0.7);
    border-radius: 9999px;
    flex-shrink: 0;
  }

  .empty-state {
    min-height: 280px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .empty-title {
    font-size: 15px;
    font-weight: 400;
    color: rgba(255, 255, 255, 0.36);
  }
</style>
