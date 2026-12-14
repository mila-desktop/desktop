<script lang="ts">
  import { onMount } from 'svelte';
  import { fade } from 'svelte/transition';
  import { cubicOut } from 'svelte/easing';
  import {
    getCachedHomeFeeds,
    loadHomeFeeds,
    type HomeSpotlightItem
  } from '../../../api/anime';
  import { isDarkTitleLogo } from '../../../api/logoTone';
  import { openWatch, player } from '../../../app/player.svelte';
  import { router } from '../../../app/router.svelte';
  import { markHeroMediaReady } from '../../../app/boot.svelte';

  const SPOTLIGHT_INTERVAL_MS = 10000;

  const initialSpotlight = getCachedHomeFeeds()?.spotlight ?? [];
  let spotlight = $state<HomeSpotlightItem[]>(initialSpotlight);
  let activeIndex = $state(0);
  let isPaused = $state(false);
  let isPlayLoading = $state(false);
  let brokenHeroLogos = $state<Record<number, boolean>>({});
  let darkHeroLogos = $state<Record<number, boolean>>({});
  let cycleTimer: number | undefined;

  let activeHero = $derived(spotlight[activeIndex] ?? spotlight[0] ?? null);
  let heroBgSrc = $derived(activeHero?.bg || activeHero?.poster || '');

  function restartAutoCycle() {
    window.clearInterval(cycleTimer);
    cycleTimer = window.setInterval(() => {
      if (isPaused || document.hidden || router.current !== 'home' || spotlight.length <= 1) return;
      activeIndex = (activeIndex + 1) % spotlight.length;
    }, SPOTLIGHT_INTERVAL_MS);
  }

  onMount(() => {
    restartAutoCycle();
    const readyFallback = window.setTimeout(() => markHeroMediaReady(), 900);

    void loadHomeFeeds().then((feeds) => {
      if (feeds.spotlight.length > 0 && feeds.spotlight !== initialSpotlight) {
        spotlight = feeds.spotlight;
        if (activeIndex >= spotlight.length) activeIndex = 0;
      }
      markHeroMediaReady();
    });

    return () => {
      window.clearInterval(cycleTimer);
      window.clearTimeout(readyFallback);
    };
  });

  async function handlePlayClick() {
    if (!activeHero || isPlayLoading) return;
    isPlayLoading = true;
    try {
      await openWatch(
        {
          title: activeHero.title,
          releaseAlias: activeHero.releaseAlias,
          shikiId: activeHero.shikiId,
          searchQueries: activeHero.searchQueries
        },
        { targetPage: 'player', directPlayer: true, autoPlay: true }
      );
    } finally {
      isPlayLoading = false;
    }
  }

  function handleMoreInfoClick() {
    if (!activeHero) return;
    void openWatch(
      {
        title: activeHero.title,
        releaseAlias: activeHero.releaseAlias,
        shikiId: activeHero.shikiId,
        searchQueries: activeHero.searchQueries
      },
      { targetPage: 'anime', autoPlay: false }
    );
  }

  function handleLogoError(shikiId: number) {
    if (brokenHeroLogos[shikiId]) return;
    brokenHeroLogos = { ...brokenHeroLogos, [shikiId]: true };
  }

  function handleLogoLoad(shikiId: number, img: HTMLImageElement) {
    if (darkHeroLogos[shikiId]) return;
    if (isDarkTitleLogo(img)) {
      darkHeroLogos = { ...darkHeroLogos, [shikiId]: true };
    }
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<section
  class="figma-hero"
  onmouseenter={() => { isPaused = true; }}
  onmouseleave={() => { isPaused = false; }}
>
  <div class="figma-hero-backdrop-layer" aria-hidden="true">
    {#if heroBgSrc}
      {#key heroBgSrc}
        <img
          src={heroBgSrc}
          alt=""
          class="figma-hero-backdrop-img"
          decoding="async"
          onload={() => markHeroMediaReady()}
          onerror={() => markHeroMediaReady()}
          in:fade={{ duration: 420, easing: cubicOut }}
          out:fade={{ duration: 320, easing: cubicOut }}
        />
      {/key}
    {/if}
    <div class="figma-hero-scrim-left"></div>
    <div class="figma-hero-scrim-bottom"></div>
  </div>

  <div class="figma-hero-content">
    {#if activeHero}
      <div class="figma-hero-logo-wrap">
        {#if activeHero.titleLogo && !brokenHeroLogos[activeHero.shikiId]}
          <img
            src={activeHero.titleLogo}
            alt={activeHero.title}
            class="figma-hero-logo-png"
            class:is-dark-logo={darkHeroLogos[activeHero.shikiId]}
            decoding="async"
            onload={(e) => handleLogoLoad(activeHero.shikiId, e.currentTarget as HTMLImageElement)}
            onerror={() => handleLogoError(activeHero.shikiId)}
          />
        {:else}
          <h1 class="figma-hero-title-fallback">{activeHero.title}</h1>
        {/if}
      </div>

      <div class="figma-hero-rank-row">
        <svg class="figma-hero-top10-svg" viewBox="0 0 28 28" aria-hidden="true">
          <rect x="0" y="0" width="28" height="28" fill="#D9D9D9" />
          <text
            x="14"
            y="10"
            text-anchor="middle"
            textLength="21"
            lengthAdjust="spacing"
            fill="#181818"
            font-family="SF Pro, sans-serif"
            font-size="8"
            font-weight="800"
          >TOP</text>
          <text
            x="14"
            y="24"
            text-anchor="middle"
            fill="#181818"
            font-family="SF Pro, sans-serif"
            font-size="16"
            font-weight="800"
            letter-spacing="-0.6"
          >10</text>
        </svg>
        <span class="figma-hero-rank-text">#{activeIndex + 1} in Anime Shows Today</span>
      </div>

      {#if activeHero.description}
        <p class="figma-hero-desc">{activeHero.description}</p>
      {/if}

      <div class="figma-hero-actions">
        <button
          type="button"
          class="figma-btn figma-btn-play"
          disabled={isPlayLoading || player.loading}
          onclick={handlePlayClick}
        >
          <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor" aria-hidden="true">
            <path d="M6.5 4.25L20 12L6.5 19.75V4.25Z" />
          </svg>
          <span>Play</span>
        </button>

        <button
          type="button"
          class="figma-btn figma-btn-info"
          onclick={handleMoreInfoClick}
        >
          <svg
            viewBox="0 0 24 24"
            width="21"
            height="21"
            fill="none"
            stroke="currentColor"
            stroke-width="1.9"
            aria-hidden="true"
          >
            <circle cx="12" cy="12" r="9.5" />
            <path d="M12 11V16.5" stroke-linecap="square" />
            <rect x="11.15" y="7" width="1.7" height="1.7" fill="currentColor" stroke="none" />
          </svg>
          <span>More Info</span>
        </button>
      </div>
    {/if}
  </div>
</section>

<style>
  .figma-hero {
    position: relative;
    width: 100%;
    min-height: clamp(440px, 73vh, 830px);
    display: flex;
    align-items: flex-end;
    background: #040404;
    overflow: hidden;
    contain: layout style;
    font-family: 'SF Pro', sans-serif;
  }

  .figma-hero-backdrop-layer {
    position: absolute;
    inset: 0;
    pointer-events: none;
    overflow: hidden;
    transform: translateZ(0);
  }

  .figma-hero-backdrop-img {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center 22%;
  }

  .figma-hero-scrim-left {
    position: absolute;
    inset: -2px;
    background:
      linear-gradient(90deg, rgba(4, 4, 4, 0.8) 0%, rgba(4, 4, 4, 0.44) 45%, rgba(4, 4, 4, 0.08) 100%);
  }

  .figma-hero-scrim-bottom {
    position: absolute;
    left: -2px;
    right: -2px;
    bottom: -2px;
    height: clamp(100px, 15vh, 170px);
    background: linear-gradient(180deg, rgba(4, 4, 4, 0) 0%, rgba(4, 4, 4, 0.85) 75%, rgba(4, 4, 4, 1) 100%);
  }

  .figma-hero-content {
    position: relative;
    z-index: 2;
    width: 100%;
    max-width: min(880px, 74vw);
    padding:
      clamp(78px, 10vh, 138px)
      clamp(20px, 2vw, 32px)
      clamp(24px, 4.2vh, 52px);
    display: flex;
    flex-direction: column;
    align-items: flex-start;
  }

  .figma-hero-logo-wrap {
    margin-bottom: clamp(12px, 1.3vw, 20px);
    max-width: min(680px, 47vw);
    display: flex;
    align-items: flex-end;
  }

  .figma-hero-logo-png {
    max-width: 100%;
    max-height: clamp(92px, 19vh, 220px);
    width: auto;
    height: auto;
    object-fit: contain;
    object-position: left bottom;
    display: block;
    filter: drop-shadow(0 2px 8px rgba(0, 0, 0, 0.72));
  }

  .figma-hero-logo-png.is-dark-logo {
    filter: brightness(0) invert(1) drop-shadow(0 2px 8px rgba(0, 0, 0, 0.78));
  }

  .figma-hero-title-fallback {
    margin: 0;
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
    font-weight: 800;
    font-size: clamp(30px, 3.6vw, 64px);
    line-height: 1.05;
    letter-spacing: -0.02em;
    text-shadow: 0 4px 20px rgba(0, 0, 0, 0.8);
  }

  .figma-hero-rank-row {
    display: flex;
    align-items: center;
    gap: clamp(9px, 0.7vw, 13px);
    margin-bottom: clamp(10px, 1vw, 16px);
  }

  .figma-hero-top10-svg {
    width: clamp(24px, 1.75vw, 32px);
    height: clamp(24px, 1.75vw, 32px);
    display: block;
    flex-shrink: 0;
  }

  .figma-hero-rank-text {
    color: rgba(255, 255, 255, 1);
    font-family: 'SF Pro', sans-serif;
    font-weight: 500;
    font-size: clamp(17px, 1.55vw, 30px);
    line-height: 1.15;
    letter-spacing: -0.015em;
  }

  .figma-hero-desc {
    margin: 0 0 clamp(16px, 1.65vw, 26px);
    max-width: min(760px, 56vw);
    color: rgba(255, 255, 255, 0.94);
    font-family: 'SF Pro', sans-serif;
    font-weight: 400;
    font-size: clamp(13.5px, 1.08vw, 21px);
    line-height: 1.38;
    text-shadow: 0 1px 10px rgba(0, 0, 0, 0.72);
    display: -webkit-box;
    -webkit-line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .figma-hero-actions {
    display: flex;
    align-items: center;
    gap: clamp(10px, 0.9vw, 16px);
  }

  .figma-btn {
    height: clamp(40px, 3vw, 56px);
    padding: 0 clamp(18px, 1.45vw, 26px);
    border: none;
    border-radius: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: clamp(8px, 0.55vw, 11px);
    font-family: 'SF Pro', sans-serif;
    font-weight: 500;
    font-size: clamp(14px, 1.12vw, 21px);
    line-height: 1;
    cursor: pointer;
    transition: background 340ms cubic-bezier(0.22, 1, 0.36, 1), color 340ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .figma-btn:disabled {
    opacity: 0.65;
    cursor: wait;
  }

  .figma-btn-play {
    background: rgba(230, 230, 230, 1);
    color: #000000;
  }

  .figma-btn-play:hover:not(:disabled) {
    background: rgba(206, 206, 206, 1);
  }

  .figma-btn-info {
    background: rgba(47, 47, 47, 0.65);
    color: rgba(217, 217, 217, 1);
  }

  .figma-btn-info:hover:not(:disabled) {
    background: rgba(68, 68, 68, 0.75);
  }
</style>
