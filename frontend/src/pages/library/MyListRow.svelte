<script lang="ts">
  import { openWatch } from '../../app/player.svelte';

  export interface MyListCardItem {
    id: string;
    shikiId: number;
    releaseAlias?: string;
    searchQueries?: string[];
    title: string;
    poster: string;
    posterPosition?: string;
    score?: number;
    tags: string[];
    episodeOrdinal?: number;
    episodeIndex?: number;
    resumeTime?: number;
  }

  interface Props {
    title: string;
    emptyText: string;
    items: MyListCardItem[];
  }

  let { title, emptyText, items }: Props = $props();
  let trackEl = $state<HTMLDivElement | null>(null);
  let brokenPosters = $state<Record<string, boolean>>({});

  function handleWheel(e: WheelEvent) {
    if (!trackEl) return;
    if (e.shiftKey && e.deltaY !== 0) {
      e.preventDefault();
      trackEl.scrollLeft += e.deltaY;
    } else if (Math.abs(e.deltaX) > Math.abs(e.deltaY) && e.deltaX !== 0) {
      e.preventDefault();
      trackEl.scrollLeft += e.deltaX;
    }
  }

  function extractSubtitle(item: MyListCardItem): string {
    const epOrSeason = item.tags.find((tag) =>
      /^(ep\s|season\b|\d+\s*(ep|season|сез|эп))/i.test(tag.trim())
    );
    if (epOrSeason) return epOrSeason;
    const yearTag = item.tags.find((tag) => /^(19|20)\d{2}$/.test(tag.trim()));
    if (yearTag) return yearTag;
    if (item.score && item.score > 0) return `★ ${item.score.toFixed(1)}`;
    return '';
  }

  function extractGenres(item: MyListCardItem, subtitle: string): string[] {
    return item.tags
      .filter((tag) => {
        const clean = tag.trim();
        if (!clean || clean === subtitle) return false;
        if (/^(ep\s|\d+\s*(ep|сез|эп)|19\d{2}$|20\d{2}$)/i.test(clean)) return false;
        return true;
      })
      .slice(0, 2);
  }

  function openItem(item: MyListCardItem) {
    void openWatch(
      {
        title: item.title,
        shikiId: item.shikiId > 0 ? item.shikiId : undefined,
        releaseAlias: item.releaseAlias,
        searchQueries: item.searchQueries
      },
      item.episodeOrdinal != null
        ? {
            episodeOrdinal: item.episodeOrdinal,
            episodeIndex: item.episodeIndex,
            resumeTime: item.resumeTime,
            targetPage: 'anime',
            autoPlay: false
          }
        : { targetPage: 'anime', autoPlay: false }
    );
  }
</script>

<section class="mylist-section">
  <div class="mylist-head">
    <h2 class="mylist-title">{title}</h2>
    <svg
      class="mylist-chevron"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2"
      stroke-linecap="square"
      stroke-linejoin="miter"
      aria-hidden="true"
    >
      <path d="M9 6L15 12L9 18" />
    </svg>
  </div>

  {#if items.length > 0}
    <div class="mylist-track" bind:this={trackEl} onwheel={handleWheel}>
      {#each items as item (item.id)}
        {@const subtitle = extractSubtitle(item)}
        {@const genres = extractGenres(item, subtitle)}
        <button
          type="button"
          class="mylist-card"
          aria-label={item.title}
          onclick={() => openItem(item)}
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
  {:else}
    <div class="mylist-empty">{emptyText}</div>
  {/if}
</section>

<style>
  .mylist-section {
    padding: 0 clamp(20px, 2vw, 32px) clamp(18px, 1.6vw, 28px);
    font-family: 'SF Pro', sans-serif;
  }

  .mylist-section:last-child {
    padding-bottom: clamp(20px, 2vw, 32px);
  }

  .mylist-head {
    display: inline-flex;
    align-items: center;
    gap: clamp(5px, 0.45vw, 8px);
    margin-bottom: clamp(10px, 0.9vw, 16px);
  }

  .mylist-title {
    margin: 0;
    color: rgba(255, 255, 255, 1);
    font-family: 'SF Pro', sans-serif;
    font-weight: 700;
    font-size: clamp(20px, 1.66vw, 32px);
    line-height: 1.12;
    letter-spacing: -0.015em;
  }

  .mylist-chevron {
    width: clamp(18px, 1.25vw, 24px);
    height: clamp(18px, 1.25vw, 24px);
    color: rgba(255, 255, 255, 0.7);
    display: block;
    flex-shrink: 0;
    pointer-events: none;
  }

  .mylist-track {
    display: flex;
    gap: 0;
    overflow-x: auto;
    overflow-y: hidden;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }

  .mylist-track::-webkit-scrollbar {
    width: 0;
    height: 0;
    display: none;
  }

  .mylist-card {
    position: relative;
    display: block;
    flex: 0 0 clamp(220px, 17.2vw, 325px);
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
  .mylist-card:focus-visible .mylist-card-scrim {
    opacity: 1;
  }

  .mylist-card:hover .mylist-card-info,
  .mylist-card:focus-visible .mylist-card-info {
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

  .mylist-empty {
    height: clamp(120px, 12vw, 180px);
    border: 1px solid rgba(255, 255, 255, 0.08);
    background: rgba(255, 255, 255, 0.02);
    color: rgba(255, 255, 255, 0.45);
    font-family: 'SF Pro', sans-serif;
    font-size: clamp(13px, 1vw, 16px);
    display: flex;
    align-items: center;
    padding: 0 clamp(16px, 1.4vw, 24px);
  }
</style>
