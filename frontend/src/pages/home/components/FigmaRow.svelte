<script lang="ts">
  import MilaLogo from '../../../themes/MilaLogo.svelte';
  import { openWatch } from '../../../app/player.svelte';
  import { isDarkTitleLogo } from '../../../api/logoTone';

  export interface FigmaRowItem {
    id: string;
    shikiId?: number;
    releaseAlias?: string;
    searchQueries: string[];
    title: string;
    titleLogo?: string;
    poster: string;
    backdrop?: string;
    fallbackPoster?: string;
    badgeText?: string;
    isTop10?: boolean;
  }

  interface Props {
    title: string;
    items: FigmaRowItem[];
  }

  let { title, items }: Props = $props();

  let fallbackLevel = $state<Record<string, number>>({});
  let brokenLogo = $state<Record<string, boolean>>({});
  let darkLogo = $state<Record<string, boolean>>({});
  let rowEl = $state<HTMLDivElement | null>(null);

  function cardSrc(item: FigmaRowItem): string {
    const level = fallbackLevel[item.id] ?? 0;
    if (level === 0) return item.backdrop || item.poster;
    if (level === 1 && item.poster && item.poster !== item.backdrop) return item.poster;
    if (level <= 2 && item.fallbackPoster) return item.fallbackPoster;
    return '';
  }

  function handleArtworkError(item: FigmaRowItem) {
    const next = (fallbackLevel[item.id] ?? 0) + 1;
    fallbackLevel = { ...fallbackLevel, [item.id]: next };
  }

  function handleLogoError(itemId: string) {
    brokenLogo = { ...brokenLogo, [itemId]: true };
  }

  function handleLogoLoad(itemId: string, img: HTMLImageElement) {
    if (isDarkTitleLogo(img)) {
      darkLogo = { ...darkLogo, [itemId]: true };
    }
  }

  function openCard(item: FigmaRowItem) {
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

  function handleWheel(e: WheelEvent) {
    if (!rowEl) return;
    if (e.shiftKey && e.deltaY !== 0) {
      e.preventDefault();
      rowEl.scrollLeft += e.deltaY;
    } else if (Math.abs(e.deltaX) > Math.abs(e.deltaY) && e.deltaX !== 0) {
      e.preventDefault();
      rowEl.scrollLeft += e.deltaX;
    }
  }
</script>

{#if items.length > 0}
  <section class="figma-row-section">
    <h2 class="figma-row-title">{title}</h2>

    <div class="figma-row-track" bind:this={rowEl} onwheel={handleWheel}>
      {#each items as item (item.id)}
        {@const artwork = cardSrc(item)}
        <button
          type="button"
          class="figma-card"
          aria-label={item.title}
          onclick={() => openCard(item)}
        >
          {#if artwork}
            <img
              src={artwork}
              alt={item.title}
              class="figma-card-img"
              loading="lazy"
              decoding="async"
              onerror={() => handleArtworkError(item)}
            />
          {/if}

          <div class="figma-card-scrim" aria-hidden="true"></div>

          <div class="figma-card-brand" aria-hidden="true">
            <MilaLogo tight class="figma-card-mila-mark" />
          </div>

          {#if item.isTop10}
            <svg class="figma-card-top10" viewBox="0 0 28 38" aria-hidden="true">
              <rect x="0" y="0" width="28" height="38" fill="#D9D9D9" />
              <text
                x="14"
                y="13"
                text-anchor="middle"
                textLength="20"
                lengthAdjust="spacing"
                fill="#212121"
                font-family="SF Pro, sans-serif"
                font-size="8.5"
                font-weight="700"
              >TOP</text>
              <text
                x="14"
                y="31.5"
                text-anchor="middle"
                fill="#212121"
                font-family="SF Pro, sans-serif"
                font-size="17"
                font-weight="800"
                letter-spacing="-0.6"
              >10</text>
            </svg>
          {/if}

          <div class="figma-card-logo-slot">
            {#if item.titleLogo && !brokenLogo[item.id]}
              <img
                src={item.titleLogo}
                alt={item.title}
                class="figma-card-logo-png"
                class:is-dark-logo={darkLogo[item.id]}
                loading="lazy"
                decoding="async"
                onload={(e) => handleLogoLoad(item.id, e.currentTarget as HTMLImageElement)}
                onerror={() => handleLogoError(item.id)}
              />
            {:else}
              <span class="figma-card-title-fallback">{item.title}</span>
            {/if}
          </div>

          {#if item.badgeText}
            <span class="figma-card-badge">{item.badgeText}</span>
          {/if}
        </button>
      {/each}
    </div>
  </section>
{/if}

<style>
  .figma-row-section {
    position: relative;
    z-index: 4;
    padding: 0 clamp(20px, 2vw, 32px) clamp(18px, 1.6vw, 28px);
    font-family: 'SF Pro', sans-serif;
  }

  .figma-row-section:last-child {
    padding-bottom: clamp(20px, 2vw, 32px);
  }

  .figma-row-title {
    margin: 0 0 clamp(8px, 0.72vw, 12px);
    color: rgba(255, 255, 255, 1);
    font-family: 'SF Pro', sans-serif;
    font-weight: 600;
    font-size: clamp(19px, 1.6vw, 30px);
    line-height: 1.15;
    letter-spacing: -0.015em;
  }

  .figma-row-track {
    display: flex;
    gap: clamp(8px, 0.58vw, 11px);
    overflow-x: auto;
    overflow-y: hidden;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }

  .figma-row-track::-webkit-scrollbar {
    width: 0;
    height: 0;
    display: none;
  }

  .figma-card {
    position: relative;
    flex: 0 0 clamp(250px, 18vw, 330px);
    aspect-ratio: 315 / 187;
    border-radius: 0;
    overflow: hidden;
    background: #141414;
    border: none;
    padding: 0;
    margin: 0;
    cursor: pointer;
    text-align: left;
  }

  .figma-card-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    transition: filter 340ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .figma-card:hover .figma-card-img {
    filter: brightness(1.08);
  }

  .figma-card-scrim {
    position: absolute;
    inset: -2px;
    background:
      linear-gradient(180deg, rgba(0, 0, 0, 0.42) 0%, rgba(0, 0, 0, 0.04) 36%, rgba(0, 0, 0, 0.22) 56%, rgba(0, 0, 0, 0.85) 100%);
    pointer-events: none;
  }

  .figma-card-brand {
    position: absolute;
    top: clamp(9px, 0.7vw, 13px);
    left: clamp(10px, 0.78vw, 14px);
    pointer-events: none;
    filter: drop-shadow(0 1px 3px rgba(0, 0, 0, 0.65));
  }

  :global(.figma-card-mila-mark) {
    width: clamp(26px, 2vw, 38px);
    height: auto;
  }

  .figma-card-top10 {
    position: absolute;
    top: 0;
    right: 0;
    width: clamp(24px, 1.6vw, 28px);
    height: clamp(32px, 2.2vw, 38px);
    display: block;
    pointer-events: none;
  }

  .figma-card-logo-slot {
    position: absolute;
    left: clamp(10px, 0.8vw, 14px);
    right: clamp(10px, 0.8vw, 14px);
    bottom: clamp(28px, 2.15vw, 38px);
    height: clamp(38px, 3vw, 56px);
    display: flex;
    align-items: flex-end;
    justify-content: center;
    pointer-events: none;
  }

  .figma-card-logo-png {
    max-width: 82%;
    max-height: 100%;
    width: auto;
    height: auto;
    object-fit: contain;
    filter: drop-shadow(0 2px 8px rgba(0, 0, 0, 0.88));
  }

  .figma-card-logo-png.is-dark-logo {
    filter: brightness(0) invert(1) drop-shadow(0 2px 8px rgba(0, 0, 0, 0.88));
  }

  .figma-card-title-fallback {
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
    font-weight: 700;
    font-size: clamp(12px, 0.95vw, 16px);
    line-height: 1.15;
    text-align: center;
    text-shadow: 0 2px 8px rgba(0, 0, 0, 0.95);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .figma-card-badge {
    position: absolute;
    left: 0;
    bottom: clamp(8px, 0.65vw, 12px);
    border-radius: 0;
    background: rgba(217, 217, 217, 0.96);
    color: rgba(33, 33, 33, 1);
    font-family: 'SF Pro', sans-serif;
    font-weight: 700;
    font-size: clamp(9px, 0.68vw, 12px);
    line-height: 1;
    letter-spacing: 0.02em;
    padding: clamp(4px, 0.32vw, 6px) clamp(7px, 0.58vw, 11px);
    pointer-events: none;
  }
</style>
