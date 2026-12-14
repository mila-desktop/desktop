<script lang="ts">
  import { onMount } from 'svelte';
  import { fade } from 'svelte/transition';
  import { cubicOut } from 'svelte/easing';
  import { getCachedHomeFeeds, loadHomeFeeds } from '../../api/anime';
  import { isDarkTitleLogo } from '../../api/logoTone';
  import { openWatch } from '../../app/player.svelte';
  import { router } from '../../app/router.svelte';

  interface NewPopularEntry {
    id: string;
    shikiId?: number;
    releaseAlias?: string;
    searchQueries: string[];
    title: string;
    titleLogo?: string;
    description: string;
    poster: string;
    shots: [string, string];
  }

  function buildEntries(feeds: ReturnType<typeof getCachedHomeFeeds>): NewPopularEntry[] {
    if (!feeds) return [];
    const out: NewPopularEntry[] = [];
    const seen = new Set<string>();

    for (const s of feeds.spotlight) {
      const key = `s:${s.shikiId}`;
      if (seen.has(key)) continue;
      seen.add(key);
      const uniqueShots = Array.from(new Set([s.previews?.[0], s.previews?.[1], s.bg, s.poster].filter(Boolean)));
      const shotA = uniqueShots[0] ?? s.bg ?? s.poster;
      const shotB = uniqueShots[1] ?? uniqueShots[0] ?? s.poster;
      out.push({
        id: `np-spot-${s.shikiId}`,
        shikiId: s.shikiId,
        releaseAlias: s.releaseAlias,
        searchQueries: s.searchQueries,
        title: s.title,
        titleLogo: s.titleLogo,
        description: s.description,
        poster: s.poster || s.bg,
        shots: [shotA, shotB]
      });
    }

    for (const r of feeds.releases) {
      const key = r.shikiId ? `s:${r.shikiId}` : r.id;
      if (seen.has(key) || !r.poster) continue;
      seen.add(key);
      const shotA = r.backdrop || r.poster;
      const shotB = r.fallbackPoster && r.fallbackPoster !== shotA ? r.fallbackPoster : r.poster;
      out.push({
        id: `np-rel-${r.id}`,
        shikiId: r.shikiId,
        releaseAlias: r.releaseAlias,
        searchQueries: r.searchQueries,
        title: r.title,
        titleLogo: r.titleLogo,
        description: r.description,
        poster: r.poster,
        shots: [shotA, shotB]
      });
    }

    return out;
  }

  let entries = $state<NewPopularEntry[]>(buildEntries(getCachedHomeFeeds()));
  let activeIdx = $state(0);
  let brokenLogos = $state<Record<string, boolean>>({});
  let darkLogos = $state<Record<string, boolean>>({});

  const active = $derived(entries[activeIdx] ?? entries[0] ?? null);

  function step(delta: -1 | 1) {
    if (entries.length <= 1) return;
    activeIdx = (activeIdx + delta + entries.length) % entries.length;
  }

  function openActive() {
    if (!active) return;
    void openWatch(
      {
        title: active.title,
        shikiId: active.shikiId,
        releaseAlias: active.releaseAlias,
        searchQueries: active.searchQueries
      },
      { targetPage: 'anime', autoPlay: false }
    );
  }

  function handleLogoLoad(id: string, img: HTMLImageElement) {
    if (isDarkTitleLogo(img)) {
      darkLogos = { ...darkLogos, [id]: true };
    }
  }

  function handleKeydown(e: KeyboardEvent) {
    if (router.current !== 'news') return;
    if (e.key === 'ArrowRight') {
      step(1);
    } else if (e.key === 'ArrowLeft') {
      step(-1);
    }
  }

  onMount(() => {
    window.addEventListener('keydown', handleKeydown);
    void loadHomeFeeds().then((feeds) => {
      const built = buildEntries(feeds);
      if (built.length > 0) {
        entries = built;
        if (activeIdx >= built.length) activeIdx = 0;
      }
    });
    return () => {
      window.removeEventListener('keydown', handleKeydown);
    };
  });
</script>

<main class="main-wrapper np-page">
  {#if active}
    <div class="np-bg-layer" aria-hidden="true">
      {#key active.id}
        <img
          src={active.poster}
          alt=""
          class="np-bg-img"
          decoding="async"
          in:fade={{ duration: 360, easing: cubicOut }}
          out:fade={{ duration: 260, easing: cubicOut }}
        />
      {/key}
      <div class="np-bg-scrim"></div>
    </div>

    {#if entries.length > 1}
      <button
        type="button"
        class="np-chevron is-left"
        aria-label="Previous title"
        onclick={() => step(-1)}
      >
        <svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square">
          <path d="M15 18L9 12L15 6" />
        </svg>
      </button>

      <button
        type="button"
        class="np-chevron is-right"
        aria-label="Next title"
        onclick={() => step(1)}
      >
        <svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square">
          <path d="M9 18L15 12L9 6" />
        </svg>
      </button>
    {/if}

    <div class="np-stage">
      <button type="button" class="np-logo-btn" onclick={openActive} aria-label={active.title}>
        {#if active.titleLogo && !brokenLogos[active.id]}
          <img
            src={active.titleLogo}
            alt={active.title}
            class="np-logo-png"
            class:is-dark-logo={darkLogos[active.id]}
            decoding="async"
            onload={(e) => handleLogoLoad(active.id, e.currentTarget as HTMLImageElement)}
            onerror={() => {
              brokenLogos = { ...brokenLogos, [active.id]: true };
            }}
          />
        {:else}
          <h1 class="np-logo-fallback">{active.title}</h1>
        {/if}
      </button>

      <div class="np-shots">
        <button type="button" class="np-shot-card" onclick={openActive} aria-label={active.title}>
          <img src={active.shots[0]} alt="" class="np-shot-img" decoding="async" />
        </button>
        <button type="button" class="np-shot-card" onclick={openActive} aria-label={active.title}>
          <img src={active.shots[1]} alt="" class="np-shot-img" decoding="async" />
        </button>
      </div>

      {#if active.description}
        <p class="np-desc">{active.description}</p>
      {/if}
    </div>
  {/if}
</main>

<style>
  .np-page {
    position: relative;
    width: 100%;
    min-height: 100vh;
    background: #040404;
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
    font-family: 'SF Pro', sans-serif;
  }

  .np-bg-layer {
    position: absolute;
    inset: 0;
    pointer-events: none;
    overflow: hidden;
  }

  .np-bg-img {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center 20%;
    filter: brightness(0.45);
  }

  .np-bg-scrim {
    position: absolute;
    inset: -2px;
    background:
      radial-gradient(ellipse at center, rgba(4, 4, 4, 0.18) 0%, rgba(4, 4, 4, 0.72) 100%),
      linear-gradient(180deg, rgba(4, 4, 4, 0.5) 0%, rgba(4, 4, 4, 0.25) 45%, rgba(4, 4, 4, 0.88) 100%);
  }

  .np-stage {
    position: relative;
    z-index: 2;
    width: 100%;
    max-width: min(1415px, 80vw);
    padding: clamp(68px, 6.2vh, 96px) clamp(24px, 3vw, 48px) clamp(28px, 4vh, 48px);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: clamp(18px, 2.4vh, 34px);
  }

  .np-logo-btn {
    border: none;
    background: transparent;
    padding: 0;
    margin: 0;
    cursor: pointer;
    max-width: min(640px, 50vw);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .np-logo-png {
    max-width: 100%;
    max-height: clamp(90px, 22vh, 260px);
    width: auto;
    height: auto;
    object-fit: contain;
    display: block;
    filter: drop-shadow(0 6px 24px rgba(0, 0, 0, 0.75));
  }

  .np-logo-png.is-dark-logo {
    filter: brightness(0) invert(1) drop-shadow(0 6px 24px rgba(0, 0, 0, 0.85));
  }

  .np-logo-fallback {
    margin: 0;
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
    font-weight: 800;
    font-size: clamp(28px, 3.6vw, 60px);
    line-height: 1.08;
    text-align: center;
    letter-spacing: -0.02em;
    text-shadow: 0 4px 20px rgba(0, 0, 0, 0.85);
  }

  .np-shots {
    width: 100%;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: clamp(14px, 1.7vw, 33px);
  }

  .np-shot-card {
    border: none;
    border-radius: 0;
    padding: 0;
    margin: 0;
    background: #141414;
    aspect-ratio: 691 / 362;
    overflow: hidden;
    cursor: pointer;
  }

  .np-shot-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    transition: filter 340ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .np-shot-card:hover .np-shot-img {
    filter: brightness(1.08);
  }

  .np-desc {
    margin: 0;
    max-width: min(920px, 68vw);
    color: rgba(255, 255, 255, 0.96);
    font-family: 'SF Pro', sans-serif;
    font-weight: 400;
    font-size: clamp(13px, 1.15vw, 22px);
    line-height: 1.42;
    text-align: left;
    text-shadow: 0 4px 4px rgba(0, 0, 0, 0.7);
    display: -webkit-box;
    -webkit-line-clamp: 4;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .np-chevron {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    z-index: 4;
    width: clamp(28px, 2vw, 36px);
    height: clamp(28px, 2vw, 36px);
    border: none;
    background: transparent;
    color: rgba(255, 255, 255, 0.5);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: color 340ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .np-chevron:hover {
    color: #ffffff;
  }

  .np-chevron.is-left {
    left: clamp(12px, 1.2vw, 24px);
  }

  .np-chevron.is-right {
    right: clamp(12px, 1.2vw, 24px);
  }
</style>
