<script lang="ts">
  import { fade } from 'svelte/transition';
  import { cubicOut } from 'svelte/easing';
  import { isLiked, toggleLike } from '../../../app/library.svelte';
  import { openWatch } from '../../../app/player.svelte';

  export interface OnlyOnMilaItem {
    id: string;
    shikiId?: number;
    releaseAlias?: string;
    searchQueries: string[];
    title: string;
    description?: string;
    poster: string;
    backdrop?: string;
    fallbackPoster?: string;
    score?: number;
    tags: string[];
  }

  interface Props {
    items: OnlyOnMilaItem[];
  }

  const PAGE_SIZE = 5;

  let { items }: Props = $props();

  let pageIndex = $state(0);
  let activeSlot = $state(1);
  let brokenPoster = $state<Record<string, boolean>>({});

  const pageCount = $derived(Math.max(1, Math.ceil(items.length / PAGE_SIZE)));
  const safePageIndex = $derived(Math.min(pageIndex, pageCount - 1));

  const visibleItems = $derived.by(() => {
    if (items.length === 0) return [] as OnlyOnMilaItem[];
    const start = safePageIndex * PAGE_SIZE;
    const slice = items.slice(start, start + PAGE_SIZE);
    if (slice.length < PAGE_SIZE && items.length >= PAGE_SIZE) {
      return items.slice(items.length - PAGE_SIZE);
    }
    return slice;
  });

  const safeActiveSlot = $derived(
    visibleItems.length === 0 ? 0 : Math.min(activeSlot, visibleItems.length - 1)
  );
  const activeItem = $derived(visibleItems[safeActiveSlot] ?? null);
  let backdropItem = $state<OnlyOnMilaItem | null>(null);

  $effect(() => {
    const next = activeItem;
    if (!next) {
      backdropItem = null;
      return;
    }
    if (!backdropItem) {
      backdropItem = next;
      return;
    }
    if (backdropItem.id === next.id) return;
    const timer = window.setTimeout(() => {
      backdropItem = next;
    }, 90);
    return () => window.clearTimeout(timer);
  });

  function goToPage(nextPage: number) {
    if (pageCount <= 1) return;
    pageIndex = ((nextPage % pageCount) + pageCount) % pageCount;
    activeSlot = Math.min(1, Math.max(0, visibleItems.length - 1));
  }

  function extractSubtitle(item: OnlyOnMilaItem): string {
    const epOrSeason = item.tags.find((t) =>
      /^(ep\s|season\b|\d+\s*(ep|season|сез|эп))/i.test(t.trim())
    );
    if (epOrSeason) return epOrSeason;
    const year = item.tags.find((t) => /^(19|20)\d{2}$/.test(t.trim()));
    if (year) return year;
    return item.score && item.score > 0 ? `★ ${item.score.toFixed(1)}` : '';
  }

  function extractGenres(item: OnlyOnMilaItem, subtitle: string): string[] {
    return item.tags
      .filter((t) => {
        const clean = t.trim();
        if (!clean || clean === subtitle) return false;
        if (/^(ep\s|\d+\s*(ep|season|сез|эп)|19\d{2}$|20\d{2}$)/i.test(clean)) return false;
        return true;
      })
      .slice(0, 2);
  }

  function openAnimeInfo(item: OnlyOnMilaItem) {
    void openWatch(
      {
        title: item.title,
        shikiId: item.shikiId,
        releaseAlias: item.releaseAlias,
        searchQueries: item.searchQueries
      },
      { targetPage: 'anime', autoPlay: false }
    );
  }

  function handlePlay(e: MouseEvent, item: OnlyOnMilaItem) {
    e.stopPropagation();
    void openWatch(
      {
        title: item.title,
        shikiId: item.shikiId,
        releaseAlias: item.releaseAlias,
        searchQueries: item.searchQueries
      },
      { targetPage: 'player', directPlayer: true, autoPlay: true }
    );
  }

  function handleLike(e: MouseEvent, item: OnlyOnMilaItem) {
    e.stopPropagation();
    toggleLike({
      shikiId: item.shikiId,
      releaseAlias: item.releaseAlias,
      searchQueries: item.searchQueries,
      title: item.title,
      description: item.description,
      poster: item.poster,
      score: item.score,
      tags: item.tags
    });
  }
</script>

{#if visibleItems.length > 0}
  <section class="only-mila-section">
    {#if backdropItem}
      <div class="only-mila-backdrop" aria-hidden="true">
        {#key backdropItem.id}
          <img
            src={backdropItem.backdrop || backdropItem.poster}
            alt=""
            class="only-mila-backdrop-img"
            decoding="async"
            in:fade={{ duration: 420, easing: cubicOut }}
            out:fade={{ duration: 320, easing: cubicOut }}
          />
        {/key}
        <div class="only-mila-backdrop-fade"></div>
      </div>
    {/if}

    <div class="only-mila-head">
      <h2 class="only-mila-title">Only on Mila</h2>
      {#if pageCount > 1}
        <div class="only-mila-dots" role="tablist" aria-label="Only on Mila pages">
          {#each Array.from({ length: pageCount }, (_, i) => i) as idx (idx)}
            <button
              type="button"
              role="tab"
              aria-selected={idx === safePageIndex}
              aria-label={`Page ${idx + 1}`}
              class="only-mila-dot"
              class:is-active={idx === safePageIndex}
              onclick={() => goToPage(idx)}
            >
              <svg viewBox="0 0 8 8" width="8" height="8" aria-hidden="true">
                <circle cx="4" cy="4" r="4" fill="currentColor" />
              </svg>
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <div class="only-mila-stage">
      {#if pageCount > 1}
        <button
          type="button"
          class="only-mila-chevron is-left"
          aria-label="Previous page"
          onclick={() => goToPage(safePageIndex - 1)}
        >
          <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square">
            <path d="M15 18L9 12L15 6" />
          </svg>
        </button>
      {/if}

      <div class="only-mila-track">
        {#each visibleItems as item, idx (item.id)}
          {@const isActive = idx === safeActiveSlot}
          {@const subtitle = extractSubtitle(item)}
          {@const genres = extractGenres(item, subtitle)}
          {@const liked = isLiked({
            shikiId: item.shikiId,
            releaseAlias: item.releaseAlias,
            title: item.title
          })}
          <!-- svelte-ignore a11y_click_events_have_key_events -->
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div
            class="only-mila-card"
            class:is-active={isActive}
            onmouseenter={() => {
              activeSlot = idx;
            }}
            onclick={() => {
              if (!isActive) {
                activeSlot = idx;
              } else {
                openAnimeInfo(item);
              }
            }}
          >
            <img
              src={brokenPoster[item.id] && item.fallbackPoster ? item.fallbackPoster : item.poster}
              alt={item.title}
              class="only-mila-card-img"
              loading="lazy"
              decoding="async"
              onerror={() => {
                if (!brokenPoster[item.id] && item.fallbackPoster) {
                  brokenPoster = { ...brokenPoster, [item.id]: true };
                }
              }}
            />

            <div class="only-mila-card-dim" aria-hidden="true"></div>
            <div class="only-mila-card-scrim" aria-hidden="true"></div>

            <div class="only-mila-card-overlay">
              <div class="only-mila-card-controls">
                <button
                  type="button"
                  class="only-mila-play"
                  aria-label={`Play ${item.title}`}
                  onclick={(e) => handlePlay(e, item)}
                >
                  <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor" aria-hidden="true">
                    <path d="M7 5L19 12L7 19V5Z" />
                  </svg>
                </button>

                <button
                  type="button"
                  class="only-mila-heart"
                  class:is-liked={liked}
                  aria-label={liked ? `Unlike ${item.title}` : `Like ${item.title}`}
                  onclick={(e) => handleLike(e, item)}
                >
                  <svg
                    viewBox="0 0 24 24"
                    width="22"
                    height="22"
                    fill={liked ? '#e43939' : 'none'}
                    stroke={liked ? '#e43939' : 'rgba(255, 255, 255, 0.85)'}
                    stroke-width="2"
                    aria-hidden="true"
                  >
                    <path d="M12 20.5s-7-4.5-9.2-8.4C1.2 9.1 2.7 5.5 6.4 4.8c2.1-.4 4.2.5 5.6 2.2 1.4-1.7 3.5-2.6 5.6-2.2 3.7.7 5.2 4.3 3.6 7.3-2.2 3.9-9.2 8.4-9.2 8.4z" />
                  </svg>
                </button>
              </div>

              <h3 class="only-mila-card-title">{item.title}</h3>

              {#if subtitle}
                <div class="only-mila-card-sub">{subtitle}</div>
              {/if}

              {#if genres.length > 0}
                <div class="only-mila-card-genres">
                  <span>{genres[0]}</span>
                  {#if genres[1]}
                    <span class="only-mila-genre-dot" aria-hidden="true"></span>
                    <span>{genres[1]}</span>
                  {/if}
                </div>
              {/if}
            </div>
          </div>
        {/each}
      </div>

      {#if pageCount > 1}
        <button
          type="button"
          class="only-mila-chevron is-right"
          aria-label="Next page"
          onclick={() => goToPage(safePageIndex + 1)}
        >
          <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square">
            <path d="M9 18L15 12L9 6" />
          </svg>
        </button>
      {/if}
    </div>
  </section>
{/if}

<style>
  .only-mila-section {
    position: relative;
    z-index: 3;
    padding: clamp(6px, 0.7vw, 12px) 0 clamp(20px, 2vw, 32px);
    overflow: hidden;
    font-family: 'SF Pro', sans-serif;
  }

  .only-mila-backdrop {
    position: absolute;
    inset: 0;
    pointer-events: none;
    overflow: hidden;
    transform: translateZ(0);
  }

  .only-mila-backdrop-img {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    opacity: 0.24;
  }

  .only-mila-backdrop-fade {
    position: absolute;
    inset: -2px;
    background: linear-gradient(
      180deg,
      rgba(4, 4, 4, 1) 0%,
      rgba(4, 4, 4, 0.45) 28%,
      rgba(4, 4, 4, 0.52) 74%,
      rgba(4, 4, 4, 1) 100%
    );
  }

  .only-mila-head {
    position: relative;
    z-index: 2;
    display: flex;
    align-items: center;
    gap: clamp(10px, 0.9vw, 16px);
    padding: 0 clamp(20px, 2vw, 32px) clamp(4px, 0.4vw, 8px);
  }

  .only-mila-title {
    margin: 0;
    color: rgba(255, 255, 255, 1);
    font-family: 'SF Pro', sans-serif;
    font-weight: 700;
    font-size: clamp(20px, 1.66vw, 32px);
    line-height: 1.15;
    letter-spacing: -0.015em;
  }

  .only-mila-dots {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .only-mila-dot {
    width: 8px;
    height: 8px;
    padding: 0;
    border: none;
    background: transparent;
    color: rgba(217, 217, 217, 0.18);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: color 340ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .only-mila-dot:hover {
    color: rgba(217, 217, 217, 0.55);
  }

  .only-mila-dot.is-active {
    color: rgba(217, 217, 217, 1);
  }

  .only-mila-stage {
    position: relative;
    z-index: 2;
    padding: clamp(14px, 1.3vw, 26px) 0;
  }

  .only-mila-track {
    display: flex;
    align-items: center;
    width: 100%;
  }

  .only-mila-card {
    position: relative;
    flex: 1 1 0;
    min-width: 0;
    aspect-ratio: 400 / 666;
    border-radius: 0;
    background: #040404;
    overflow: hidden;
    clip-path: inset(0);
    isolation: isolate;
    cursor: pointer;
    z-index: 1;
    transform: translateZ(0) scale(1);
    will-change: transform;
    transition: transform 400ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .only-mila-card:first-child {
    transform-origin: left center;
  }

  .only-mila-card:last-child {
    transform-origin: right center;
  }

  .only-mila-card.is-active {
    z-index: 4;
    transform: translateZ(0) scale(1.09);
  }

  .only-mila-card-img {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    clip-path: inset(0);
    transition: clip-path 380ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .only-mila-card.is-active .only-mila-card-img {
    clip-path: inset(0 0 3px 0);
  }

  .only-mila-card-dim {
    position: absolute;
    inset: -10px;
    z-index: 1;
    background: rgba(4, 4, 4, 0.32);
    opacity: 1;
    pointer-events: none;
    transition: opacity 400ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .only-mila-card.is-active .only-mila-card-dim {
    opacity: 0;
  }

  .only-mila-card-scrim {
    position: absolute;
    inset: -10px;
    z-index: 2;
    background: linear-gradient(
      180deg,
      rgba(4, 4, 4, 0) 34%,
      rgba(4, 4, 4, 0.76) 68%,
      rgba(4, 4, 4, 1) 86%,
      rgba(4, 4, 4, 1) 100%
    );
    opacity: 0;
    will-change: opacity;
    pointer-events: none;
    transition: opacity 400ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .only-mila-card.is-active .only-mila-card-scrim {
    opacity: 1;
  }

  .only-mila-card-overlay {
    position: absolute;
    z-index: 3;
    left: clamp(12px, 1.1vw, 22px);
    right: clamp(12px, 1.1vw, 22px);
    bottom: clamp(14px, 1.3vw, 24px);
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: clamp(4px, 0.35vw, 7px);
    opacity: 0;
    transform: translateY(10px);
    pointer-events: none;
    transition:
      opacity 380ms cubic-bezier(0.22, 1, 0.36, 1),
      transform 420ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .only-mila-card.is-active .only-mila-card-overlay {
    opacity: 1;
    transform: translateY(0);
    pointer-events: auto;
  }

  .only-mila-card-controls {
    display: flex;
    align-items: center;
    gap: clamp(10px, 0.8vw, 14px);
    margin-bottom: clamp(4px, 0.35vw, 6px);
  }

  .only-mila-play {
    width: clamp(32px, 2.25vw, 44px);
    height: clamp(32px, 2.25vw, 44px);
    border: none;
    border-radius: 50%;
    background: rgba(217, 217, 217, 1);
    color: #000000;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding-left: 2px;
    cursor: pointer;
    transition: background 320ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .only-mila-play:hover {
    background: #ffffff;
  }

  .only-mila-heart {
    width: clamp(26px, 1.7vw, 32px);
    height: clamp(26px, 1.7vw, 32px);
    padding: 0;
    border: none;
    background: transparent;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: opacity 320ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .only-mila-heart:hover {
    opacity: 0.8;
  }

  .only-mila-card-title {
    margin: 0;
    color: rgba(255, 255, 255, 1);
    font-family: 'SF Pro', sans-serif;
    font-weight: 500;
    font-size: clamp(16px, 1.65vw, 32px);
    line-height: 1.14;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .only-mila-card-sub {
    color: rgba(255, 255, 255, 0.7);
    font-family: 'SF Pro', sans-serif;
    font-weight: 400;
    font-size: clamp(11.5px, 1vw, 19px);
    line-height: 1.2;
  }

  .only-mila-card-genres {
    display: flex;
    align-items: center;
    gap: clamp(6px, 0.5vw, 9px);
    color: rgba(255, 255, 255, 0.7);
    font-family: 'SF Pro', sans-serif;
    font-weight: 400;
    font-size: clamp(11.5px, 1vw, 19px);
    line-height: 1.2;
    white-space: nowrap;
    overflow: hidden;
  }

  .only-mila-genre-dot {
    width: 4px;
    height: 4px;
    background: rgba(255, 255, 255, 0.7);
    border-radius: 9999px;
    flex-shrink: 0;
  }

  .only-mila-chevron {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    z-index: 6;
    width: clamp(28px, 2vw, 36px);
    height: clamp(28px, 2vw, 36px);
    border: none;
    background: transparent;
    color: rgba(255, 255, 255, 0.65);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: color 340ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .only-mila-chevron:hover {
    color: #ffffff;
  }

  .only-mila-chevron.is-left {
    left: clamp(8px, 0.9vw, 18px);
  }

  .only-mila-chevron.is-right {
    right: clamp(8px, 0.9vw, 18px);
  }
</style>
