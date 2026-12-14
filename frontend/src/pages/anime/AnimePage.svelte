<script lang="ts">
  import { onMount } from 'svelte';
  import {
    buildMetaTags,
    fetchSingleTitleLogo,
    pickArtworkDescription,
    type AnimeSeasonEntry
  } from '../../api/anime';
  import { isDarkTitleLogo } from '../../api/logoTone';
  import { watchHistory } from '../../app/history.svelte';
  import { isLiked, toggleLike } from '../../app/library.svelte';
  import { openAnimePlayer, player, switchSeason } from '../../app/player.svelte';
  import { goBack } from '../../app/router.svelte';
  import { loadPlayerPage } from '..';

  let titleLogo = $state('');
  let logoBroken = $state(false);
  let logoDark = $state(false);
  let seasonMenuOpen = $state(false);
  let logoReqToken = 0;
  let lastLogoKey = '';

  onMount(() => {
    void loadPlayerPage.load();
  });

  const currentShikiId = $derived(player.shikiArt?.id ?? player.target?.shikiId ?? 0);

  const displayTitle = $derived(
    player.shikiArt?.english || player.shikiArt?.name || player.release?.title || player.title || 'Anime'
  );

  const posterUrl = $derived(
    player.shikiArt?.posterOriginal ||
      player.shikiArt?.posterMain ||
      player.release?.poster ||
      ''
  );

  const backdropUrl = $derived(
    player.shikiArt?.screenshots?.[0] ||
      player.release?.banner ||
      posterUrl
  );

  const descriptionText = $derived(
    pickArtworkDescription(player.shikiArt) || ''
  );

  const yearText = $derived(
    player.shikiArt?.year
      ? String(player.shikiArt.year)
      : player.release?.year
        ? String(player.release.year)
        : ''
  );

  const genresList = $derived(player.shikiArt?.genres ?? []);

  const episodes = $derived(player.release?.episodes ?? []);

  const totalEpisodes = $derived(
    episodes.length || player.shikiArt?.episodes || 0
  );

  const seasonsCount = $derived(player.seasons.length);

  const activeSeasonIndex = $derived.by(() => {
    if (player.seasons.length === 0) return 0;
    const relId = player.release?.id;
    const relAlias = player.release?.alias;
    const idx = player.seasons.findIndex(
      (s) => (relId != null && s.id === relId) || (relAlias && s.alias === relAlias)
    );
    return idx >= 0 ? idx : 0;
  });

  const seasonLabel = $derived.by(() => {
    if (player.seasons.length > 0) {
      const current = player.seasons[activeSeasonIndex];
      return current?.shortLabel || `Season ${activeSeasonIndex + 1}`;
    }
    return 'Season 1';
  });

  const seasonCountLabel = $derived.by(() => {
    if (seasonsCount > 1) return `${seasonsCount} seasons`;
    if (totalEpisodes > 0) return `${totalEpisodes} episodes`;
    return '1 season';
  });

  const historyEntry = $derived.by(() => {
    const alias = player.release?.alias || player.target?.releaseAlias;
    const normTitle = displayTitle.trim().toLowerCase();
    return (
      watchHistory.entries.find((e) => {
        if (currentShikiId > 0 && e.shikiId === currentShikiId) return true;
        if (alias && e.releaseAlias === alias) return true;
        return Boolean(normTitle && e.title.trim().toLowerCase() === normTitle);
      }) ?? null
    );
  });

  const watchedOrdinal = $derived(historyEntry?.episodeOrdinal ?? 0);
  const progressTotal = $derived(
    Math.max(watchedOrdinal, historyEntry?.totalEpisodes || totalEpisodes || 1)
  );
  const progressPct = $derived(
    historyEntry ? Math.min(100, Math.max(6, (watchedOrdinal / progressTotal) * 100)) : 0
  );

  const liked = $derived(
    isLiked({
      shikiId: currentShikiId > 0 ? currentShikiId : undefined,
      releaseAlias: player.release?.alias || player.target?.releaseAlias,
      title: displayTitle
    })
  );

  const statusText = $derived.by(() => {
    const parts: string[] = [];
    if (player.shikiArt?.score && player.shikiArt.score > 0) {
      parts.push(`Rating ${player.shikiArt.score.toFixed(1)}`);
    }
    if (player.shikiArt?.status) {
      parts.push(player.shikiArt.status);
    }
    return parts.join(', ');
  });

  $effect(() => {
    const shikiId = currentShikiId;
    const title = displayTitle;
    const titleEn = player.shikiArt?.english || player.shikiArt?.name || title;

    if (!shikiId && (!title || title === 'Anime')) {
      lastLogoKey = '';
      titleLogo = '';
      logoBroken = false;
      logoDark = false;
      return;
    }

    const nextKey = shikiId > 0 ? `id:${shikiId}` : `t:${title.trim().toLowerCase()}`;
    if (nextKey === lastLogoKey) return;
    lastLogoKey = nextKey;

    const token = ++logoReqToken;
    titleLogo = '';
    logoBroken = false;
    logoDark = false;

    void fetchSingleTitleLogo({
      malId: shikiId > 0 ? shikiId : undefined,
      shikiId: shikiId > 0 ? shikiId : undefined,
      title,
      titleEnglish: titleEn
    }).then((url) => {
      if (token === logoReqToken && url) {
        titleLogo = url;
      }
    });
  });

  function formatDurationMin(rawSec?: number | null): string {
    const sec = rawSec && rawSec > 0 ? rawSec : 0;
    if (sec >= 60) return `${Math.round(sec / 60)}m`;
    return '24m';
  }

  function handlePrimaryPlay() {
    if (historyEntry) {
      openAnimePlayer({
        episodeIndex: historyEntry.episodeIndex,
        episodeOrdinal: historyEntry.episodeOrdinal
      });
    } else {
      openAnimePlayer();
    }
  }

  function handleLikeToggle() {
    toggleLike({
      shikiId: currentShikiId > 0 ? currentShikiId : undefined,
      releaseAlias: player.release?.alias || player.target?.releaseAlias,
      searchQueries: player.target?.searchQueries,
      title: displayTitle,
      description: descriptionText,
      poster: posterUrl,
      score: player.shikiArt?.score,
      tags: player.shikiArt ? buildMetaTags(player.shikiArt) : genresList
    });
  }

  function handleSelectSeason(season: AnimeSeasonEntry) {
    seasonMenuOpen = false;
    void switchSeason(season);
  }

  let selectedArcIndex = $state(0);
  const useArcs = $derived(player.seasons.length <= 1 && player.arcs.length > 1);
  const activeArc = $derived(
    useArcs ? (player.arcs[selectedArcIndex] ?? player.arcs[0] ?? null) : null
  );

  $effect(() => {
    if (!useArcs) {
      selectedArcIndex = 0;
      return;
    }
    const targetOrd = watchedOrdinal > 0 ? watchedOrdinal : 1;
    const found = player.arcs.findIndex((a) => targetOrd >= a.from && targetOrd <= a.to);
    selectedArcIndex = found >= 0 ? found : 0;
  });

  const displayedEpisodes = $derived.by(() => {
    const indexed = episodes.map((ep, index) => ({ ep, index }));
    if (!useArcs || !activeArc) return indexed;
    const filtered = indexed.filter(({ ep, index }) => {
      const ord = ep.ordinal > 0 ? ep.ordinal : index + 1;
      return ord >= activeArc.from && ord <= activeArc.to;
    });
    return filtered.length > 0 ? filtered : indexed;
  });
</script>

<main class="main-wrapper anime-figma-page">
  <section class="anime-hero">
    <div class="anime-hero-bg" aria-hidden="true">
      {#if backdropUrl}
        <img src={backdropUrl} alt="" class="anime-hero-bg-img" decoding="async" />
      {/if}
      <div class="anime-hero-scrim-left"></div>
      <div class="anime-hero-scrim-bottom"></div>
    </div>

    <button type="button" class="anime-back-btn" aria-label="Back" onclick={() => goBack()}>
      <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square">
        <path d="M15 18L9 12L15 6" />
      </svg>
    </button>

    <div class="anime-hero-inner">
      <div class="anime-logo-wrap">
        {#if titleLogo && !logoBroken}
          <img
            src={titleLogo}
            alt={displayTitle}
            class="anime-logo-png"
            class:is-dark-logo={logoDark}
            decoding="async"
            onload={(e) => {
              if (isDarkTitleLogo(e.currentTarget as HTMLImageElement)) {
                logoDark = true;
              }
            }}
            onerror={() => {
              logoBroken = true;
            }}
          />
        {:else}
          <h1 class="anime-title-fallback">{displayTitle}</h1>
        {/if}
      </div>

      {#if historyEntry}
        <div class="anime-progress-row">
          <div class="anime-progress-track">
            <div class="anime-progress-fill" style="width: {progressPct}%;"></div>
          </div>
          <span class="anime-progress-count">{watchedOrdinal} / {progressTotal}</span>
        </div>
      {/if}

      <div class="anime-actions-row">
        <button
          type="button"
          class="anime-play-btn"
          disabled={player.loading && episodes.length === 0}
          onclick={handlePrimaryPlay}
        >
          <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor" aria-hidden="true">
            <path d="M6.5 4.25L20 12L6.5 19.75V4.25Z" />
          </svg>
          <span>{historyEntry ? 'Resume' : 'Play'}</span>
        </button>

        <button
          type="button"
          class="anime-like-btn"
          class:is-liked={liked}
          aria-label={liked ? 'Remove from likes' : 'Add to likes'}
          onclick={handleLikeToggle}
        >
          <svg
            viewBox="0 0 24 24"
            width="24"
            height="24"
            fill={liked ? '#ef3131' : 'none'}
            stroke={liked ? '#ef3131' : 'rgba(255, 255, 255, 0.8)'}
            stroke-width="2"
            aria-hidden="true"
          >
            <path d="M12 20.5s-7-4.5-9.2-8.4C1.2 9.1 2.7 5.5 6.4 4.8c2.1-.4 4.2.5 5.6 2.2 1.4-1.7 3.5-2.6 5.6-2.2 3.7.7 5.2 4.3 3.6 7.3-2.2 3.9-9.2 8.4-9.2 8.4z" />
          </svg>
        </button>
      </div>

      <div class="anime-meta-grid">
        <div class="anime-meta-left">
          <div class="anime-meta-line">
            {#if yearText}
              <span>{yearText}</span>
            {/if}
            {#if player.shikiArt?.score && player.shikiArt.score > 0}
              <span class="anime-rating-dot">{player.shikiArt.score.toFixed(1)}</span>
            {/if}
            <span>{seasonCountLabel}</span>
          </div>

          {#if descriptionText}
            <p class="anime-synopsis">{descriptionText}</p>
          {/if}
        </div>

        <div class="anime-meta-right">
          {#if genresList.length > 0}
            <p class="anime-meta-kv">
              <span class="anime-meta-label">Genres:</span>
              <span class="anime-meta-val">{genresList.join(', ')}</span>
            </p>
          {/if}
          {#if statusText}
            <p class="anime-meta-kv">
              <span class="anime-meta-label">Info:</span>
              <span class="anime-meta-val">{statusText}</span>
            </p>
          {/if}
        </div>
      </div>
    </div>
  </section>

  <section class="anime-episodes-section">
    <div class="anime-episodes-head">
      <h2 class="anime-episodes-title">Episodes</h2>

      <div class="anime-season-wrap">
        {#if player.seasons.length > 1}
          <button
            type="button"
            class="anime-season-btn"
            aria-expanded={seasonMenuOpen}
            onclick={() => {
              seasonMenuOpen = !seasonMenuOpen;
            }}
          >
            <span>{seasonLabel}</span>
            <svg
              class="anime-season-chevron"
              class:is-open={seasonMenuOpen}
              viewBox="0 0 24 24"
              width="18"
              height="18"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="square"
            >
              <path d="M6 9L12 15L18 9" />
            </svg>
          </button>

          {#if seasonMenuOpen}
            <div class="anime-season-menu" role="listbox">
              {#each player.seasons as season, sIdx (season.id)}
                <button
                  type="button"
                  role="option"
                  aria-selected={sIdx === activeSeasonIndex}
                  class="anime-season-option"
                  class:is-active={sIdx === activeSeasonIndex}
                  onclick={() => handleSelectSeason(season)}
                >
                  {season.shortLabel || season.title || `Season ${sIdx + 1}`}
                </button>
              {/each}
            </div>
          {/if}
        {:else if useArcs && activeArc}
          <button
            type="button"
            class="anime-season-btn"
            aria-expanded={seasonMenuOpen}
            onclick={() => {
              seasonMenuOpen = !seasonMenuOpen;
            }}
          >
            <span>Arc: {activeArc.name}</span>
            <svg
              class="anime-season-chevron"
              class:is-open={seasonMenuOpen}
              viewBox="0 0 24 24"
              width="18"
              height="18"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="square"
            >
              <path d="M6 9L12 15L18 9" />
            </svg>
          </button>

          {#if seasonMenuOpen}
            <div class="anime-season-menu is-arc-menu" role="listbox">
              {#each player.arcs as arc, aIdx (arc.index)}
                <button
                  type="button"
                  role="option"
                  aria-selected={aIdx === selectedArcIndex}
                  class="anime-season-option is-arc-option"
                  class:is-active={aIdx === selectedArcIndex}
                  onclick={() => {
                    selectedArcIndex = aIdx;
                    seasonMenuOpen = false;
                  }}
                >
                  <span class="anime-arc-name">Arc {arc.index}: {arc.name}</span>
                  <span class="anime-arc-range">{arc.from}–{arc.to}</span>
                </button>
              {/each}
            </div>
          {/if}
        {:else}
          <span class="anime-season-static">{seasonLabel}</span>
        {/if}
      </div>
    </div>

    {#if player.loading && episodes.length === 0}
      <div class="anime-episodes-state">Loading episodes...</div>
    {:else if player.error && episodes.length === 0}
      <div class="anime-episodes-state">{player.error}</div>
    {:else if episodes.length === 0}
      <div class="anime-episodes-state">No episodes available yet.</div>
    {:else}
      <div class="anime-episodes-list">
        {#each displayedEpisodes as { ep, index } (ep.id ?? ep.ordinal ?? index)}
          {@const epDesc = ep.description || descriptionText}
          <button
            type="button"
            class="anime-ep-row"
            onclick={() => openAnimePlayer({ episodeIndex: index, episodeOrdinal: ep.ordinal })}
          >
            <span class="anime-ep-num">{ep.ordinal ?? index + 1}</span>

            <div class="anime-ep-thumb">
              {#if ep.preview || backdropUrl}
                <img
                  src={ep.preview || backdropUrl}
                  alt={ep.name || `Episode ${ep.ordinal ?? index + 1}`}
                  class="anime-ep-thumb-img"
                  loading="lazy"
                  decoding="async"
                />
              {/if}
            </div>

            <div class="anime-ep-body">
              <div class="anime-ep-title">{ep.name || `Episode ${ep.ordinal ?? index + 1}`}</div>
              {#if epDesc}
                <div class="anime-ep-desc">{epDesc}</div>
              {/if}
            </div>

            <span class="anime-ep-duration">{formatDurationMin(ep.duration)}</span>
          </button>
        {/each}
      </div>
    {/if}
  </section>
</main>

<style>
  .anime-figma-page {
    width: 100%;
    min-height: 100vh;
    background: #040404;
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
  }

  .anime-hero {
    position: relative;
    width: 100%;
    min-height: clamp(460px, 72vh, 809px);
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
    overflow: hidden;
    contain: layout style;
  }

  .anime-hero-bg {
    position: absolute;
    inset: 0;
    pointer-events: none;
    overflow: hidden;
    transform: translateZ(0);
  }

  .anime-hero-bg-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center 22%;
    display: block;
  }

  .anime-hero-scrim-left {
    position: absolute;
    inset: -2px;
    background: linear-gradient(
      90deg,
      rgba(4, 4, 4, 0.86) 0%,
      rgba(4, 4, 4, 0.48) 46%,
      rgba(4, 4, 4, 0.14) 100%
    );
  }

  .anime-hero-scrim-bottom {
    position: absolute;
    left: -2px;
    right: -2px;
    bottom: -2px;
    height: clamp(140px, 24vh, 260px);
    background: linear-gradient(
      180deg,
      rgba(4, 4, 4, 0) 0%,
      rgba(4, 4, 4, 0.85) 68%,
      rgba(4, 4, 4, 1) 100%
    );
  }

  .anime-back-btn {
    position: absolute;
    top: clamp(56px, 4.2vw, 76px);
    left: clamp(20px, 2vw, 32px);
    z-index: 3;
    width: 32px;
    height: 32px;
    border: none;
    background: transparent;
    color: rgba(255, 255, 255, 0.6);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: color 340ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .anime-back-btn:hover {
    color: #ffffff;
  }

  .anime-hero-inner {
    position: relative;
    z-index: 2;
    width: 100%;
    padding:
      clamp(96px, 12vh, 170px)
      clamp(20px, 2vw, 32px)
      clamp(22px, 2.4vw, 36px);
    display: flex;
    flex-direction: column;
    align-items: flex-start;
  }

  .anime-logo-wrap {
    max-width: min(640px, 48vw);
    margin-bottom: clamp(14px, 1.4vw, 22px);
  }

  .anime-logo-png {
    max-width: 100%;
    max-height: clamp(92px, 20vh, 230px);
    width: auto;
    height: auto;
    object-fit: contain;
    object-position: left bottom;
    display: block;
    filter: drop-shadow(0 2px 8px rgba(0, 0, 0, 0.72));
  }

  .anime-logo-png.is-dark-logo {
    filter: brightness(0) invert(1) drop-shadow(0 2px 8px rgba(0, 0, 0, 0.78));
  }

  .anime-title-fallback {
    margin: 0;
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
    font-weight: 800;
    font-size: clamp(28px, 3.4vw, 58px);
    line-height: 1.06;
    letter-spacing: -0.02em;
    text-shadow: 0 4px 20px rgba(0, 0, 0, 0.85);
  }

  .anime-progress-row {
    width: 100%;
    max-width: min(580px, 46vw);
    display: flex;
    align-items: center;
    gap: clamp(10px, 0.9vw, 14px);
    margin-bottom: clamp(14px, 1.3vw, 20px);
  }

  .anime-progress-track {
    flex: 1 1 auto;
    height: 4px;
    background: rgba(255, 255, 255, 0.24);
    box-shadow: 0 1px 6px rgba(0, 0, 0, 0.65);
    overflow: hidden;
  }

  .anime-progress-fill {
    height: 100%;
    background: rgba(255, 255, 255, 0.96);
    transition: width 260ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .anime-progress-count {
    color: rgba(255, 255, 255, 0.9);
    font-size: clamp(13px, 1.05vw, 19px);
    font-weight: 500;
    white-space: nowrap;
    text-shadow: 0 1px 8px rgba(0, 0, 0, 0.92), 0 0 2px rgba(0, 0, 0, 0.92);
  }

  .anime-actions-row {
    display: flex;
    align-items: center;
    gap: clamp(12px, 1vw, 18px);
    margin-bottom: clamp(20px, 2vw, 32px);
  }

  .anime-play-btn {
    height: clamp(40px, 3vw, 56px);
    padding: 0 clamp(20px, 1.6vw, 28px);
    border: none;
    border-radius: 0;
    background: rgba(217, 217, 217, 1);
    color: #000000;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: clamp(8px, 0.6vw, 12px);
    font-family: 'SF Pro', sans-serif;
    font-size: clamp(14px, 1.12vw, 22px);
    font-weight: 500;
    cursor: pointer;
    transition: background 340ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .anime-play-btn:hover:not(:disabled) {
    background: #ffffff;
  }

  .anime-play-btn:disabled {
    opacity: 0.6;
    cursor: wait;
  }

  .anime-like-btn {
    width: clamp(40px, 3vw, 56px);
    height: clamp(40px, 3vw, 56px);
    border: none;
    border-radius: 0;
    background: transparent;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: opacity 340ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .anime-like-btn:hover {
    opacity: 0.8;
  }

  .anime-meta-grid {
    width: 100%;
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: clamp(24px, 3vw, 48px);
  }

  .anime-meta-left {
    flex: 1 1 auto;
    max-width: min(676px, 56vw);
  }

  .anime-meta-line {
    display: flex;
    align-items: center;
    gap: clamp(10px, 0.9vw, 16px);
    color: rgba(255, 255, 255, 0.55);
    font-size: clamp(14px, 1.12vw, 22px);
    font-weight: 500;
    margin-bottom: clamp(10px, 1vw, 16px);
  }

  .anime-rating-dot {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 2px 6px;
    background: rgba(220, 9, 16, 0.92);
    color: #ffffff;
    font-size: clamp(11px, 0.85vw, 15px);
    font-weight: 700;
    line-height: 1.1;
  }

  .anime-synopsis {
    margin: 0;
    color: rgba(255, 255, 255, 0.6);
    font-size: clamp(13px, 1.08vw, 21px);
    line-height: 1.42;
    text-shadow: 0 4px 4px rgba(0, 0, 0, 0.68);
    display: -webkit-box;
    -webkit-line-clamp: 4;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .anime-meta-right {
    flex: 0 1 min(380px, 30vw);
    display: flex;
    flex-direction: column;
    gap: clamp(8px, 0.8vw, 14px);
    text-align: left;
  }

  .anime-meta-kv {
    margin: 0;
    font-size: clamp(12.5px, 1.04vw, 20px);
    line-height: 1.38;
    text-shadow: 0 4px 4px rgba(0, 0, 0, 0.68);
  }

  .anime-meta-label {
    color: rgba(255, 255, 255, 0.45);
    margin-right: 6px;
  }

  .anime-meta-val {
    color: rgba(255, 255, 255, 0.88);
  }

  .anime-episodes-section {
    padding: clamp(12px, 1.2vw, 22px) 0 clamp(24px, 2.4vw, 36px);
  }

  .anime-episodes-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 clamp(20px, 2vw, 32px);
    margin-bottom: clamp(14px, 1.3vw, 24px);
  }

  .anime-episodes-title {
    margin: 0;
    color: #ffffff;
    font-weight: 700;
    font-size: clamp(20px, 1.66vw, 32px);
    line-height: 1.15;
    letter-spacing: -0.015em;
  }

  .anime-season-wrap {
    position: relative;
  }

  .anime-season-btn {
    border: none;
    background: transparent;
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
    font-weight: 700;
    font-size: clamp(16px, 1.45vw, 28px);
    display: inline-flex;
    align-items: center;
    gap: 8px;
    cursor: pointer;
    padding: 4px 0;
    transition: opacity 200ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .anime-season-btn:hover {
    opacity: 0.82;
  }

  .anime-season-chevron {
    transition: transform 200ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .anime-season-chevron.is-open {
    transform: rotate(180deg);
  }

  .anime-season-static {
    color: #ffffff;
    font-weight: 700;
    font-size: clamp(16px, 1.45vw, 28px);
  }

  .anime-season-menu {
    position: absolute;
    top: calc(100% + 6px);
    right: 0;
    min-width: 190px;
    max-height: 360px;
    overflow-y: auto;
    scrollbar-width: none;
    padding: 4px 0;
    background: rgba(16, 16, 16, 0.96);
    border: none;
    box-shadow: 0 18px 44px rgba(0, 0, 0, 0.78);
    z-index: 20;
    display: flex;
    flex-direction: column;
  }

  .anime-season-menu::-webkit-scrollbar {
    display: none;
  }

  .anime-season-menu.is-arc-menu {
    min-width: 310px;
    max-width: min(440px, 85vw);
  }

  .anime-season-option {
    border: none;
    background: transparent;
    color: rgba(255, 255, 255, 0.8);
    font-family: 'SF Pro', sans-serif;
    font-size: 14px;
    text-align: left;
    padding: 10px 14px;
    cursor: pointer;
    transition: background 180ms ease, color 180ms ease;
  }

  .anime-season-option.is-arc-option {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }

  .anime-arc-name {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .anime-arc-range {
    flex-shrink: 0;
    font-size: 12px;
    color: rgba(255, 255, 255, 0.42);
    font-variant-numeric: tabular-nums;
  }

  .anime-season-option:hover,
  .anime-season-option.is-active {
    background: rgba(255, 255, 255, 0.08);
    color: #ffffff;
  }

  .anime-episodes-state {
    color: rgba(255, 255, 255, 0.5);
    font-size: clamp(13px, 1vw, 17px);
    padding: 18px clamp(20px, 2vw, 32px);
  }

  .anime-episodes-list {
    display: flex;
    flex-direction: column;
    gap: clamp(6px, 0.65vw, 12px);
  }

  .anime-ep-row {
    width: 100%;
    border: none;
    border-radius: 0;
    background: transparent;
    padding: clamp(10px, 0.8vw, 14px) clamp(20px, 2vw, 32px);
    display: grid;
    grid-template-columns: clamp(32px, 3.2vw, 56px) clamp(136px, 11.2vw, 210px) minmax(0, 1fr) auto;
    align-items: center;
    gap: clamp(12px, 1.2vw, 22px);
    font-family: 'SF Pro', sans-serif;
    text-align: left;
    cursor: pointer;
    contain: layout style paint;
    content-visibility: auto;
    contain-intrinsic-size: auto 136px;
    transition: background-color 280ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .anime-ep-row:hover {
    background: rgba(255, 255, 255, 0.05);
  }

  .anime-ep-num {
    color: rgba(255, 255, 255, 0.7);
    font-weight: 600;
    font-size: clamp(17px, 1.5vw, 28px);
    text-align: center;
  }

  .anime-ep-thumb {
    width: 100%;
    aspect-ratio: 210 / 127;
    background: #141414;
    overflow: hidden;
  }

  .anime-ep-thumb-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .anime-ep-body {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: clamp(4px, 0.4vw, 7px);
  }

  .anime-ep-title {
    color: rgba(255, 255, 255, 0.92);
    font-weight: 600;
    font-size: clamp(14px, 1.15vw, 22px);
    line-height: 1.2;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .anime-ep-desc {
    color: rgba(255, 255, 255, 0.58);
    font-weight: 400;
    font-size: clamp(12px, 1vw, 19px);
    line-height: 1.32;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .anime-ep-duration {
    color: rgba(255, 255, 255, 0.8);
    font-weight: 400;
    font-size: clamp(13px, 1.08vw, 21px);
    white-space: nowrap;
    align-self: flex-start;
    padding-top: 4px;
  }
</style>
