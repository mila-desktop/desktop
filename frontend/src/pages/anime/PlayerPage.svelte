<script lang="ts">
  import { onDestroy } from 'svelte';
  import { fade } from 'svelte/transition';
  import { MorphIcon } from 'morphicons/svelte';
  import { PictureInPicture2, RefreshCw } from 'lucide';

  import MainButton from '../../marlakit/button/MainButton.svelte';
  import SecondButton from '../../marlakit/button/SecondButton.svelte';
  import { pickArtworkDescription, type AnimeSeasonEntry } from '../../api/anime';
  import { goBack } from '../../app/router.svelte';
  import {
    expandCustomPip,
    player,
    retryWatch,
    selectEpisode,
    setInlinePlayerStage,
    switchSeason
  } from '../../app/player.svelte';
  import { t } from '../../app/i18n.svelte';

  let playerSectionEl = $state<HTMLElement | null>(null);
  let inlineStageEl = $state<HTMLDivElement | null>(null);
  let seasonMenuOpen = $state(false);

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

  const episodes = $derived(player.release?.episodes ?? []);
  const currentEpisode = $derived(episodes[player.episodeIndex] ?? null);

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

  $effect(() => {
    const slot = inlineStageEl;
    setInlinePlayerStage(slot);
    return () => {
      if (player.inlineStageEl === slot) {
        setInlinePlayerStage(null);
      }
    };
  });

  onDestroy(() => {
    setInlinePlayerStage(null);
  });

  function scrollToPlayer() {
    playerSectionEl?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }

  function formatDurationMin(rawSec?: number | null): string {
    const sec = rawSec && rawSec > 0 ? rawSec : 0;
    if (sec >= 60) return `${Math.round(sec / 60)}m`;
    return '24m';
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
    const curOrd = currentEpisode?.ordinal ?? player.episodeIndex + 1;
    const found = player.arcs.findIndex((a) => curOrd >= a.from && curOrd <= a.to);
    if (found >= 0) {
      selectedArcIndex = found;
    }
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

<main class="main-wrapper figma-player-page">
  <section class="player-stage-section" bind:this={playerSectionEl} aria-label="Video player">
    <div class="player-top-drag" aria-hidden="true"></div>

    <button type="button" class="player-back-btn" aria-label={t('anime.back')} onclick={() => goBack()}>
      <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square">
        <path d="M15 18L9 12L15 6" />
      </svg>
    </button>

    {#if player.loading}
      <div class="stage-state" role="status" aria-label={t('anime.loading')} transition:fade={{ duration: 200 }}>
        <div class="spinner" aria-hidden="true"></div>
      </div>
    {:else if player.error}
      <div class="stage-state">
        <p class="error-text">{player.error}</p>
        <MainButton onclick={retryWatch}>
          {#snippet icon()}
            <MorphIcon icon={RefreshCw} size={15} strokeWidth={2} />
          {/snippet}
          {t('anime.retry')}
        </MainButton>
      </div>
    {:else if currentEpisode}
      <div
        class="player-inline-slot"
        class:is-hidden={player.pipMode && !player.pipDismissed}
        bind:this={inlineStageEl}
      ></div>
      {#if player.pipMode && !player.pipDismissed}
        <div class="stage-state" transition:fade={{ duration: 200 }}>
          <span>Playing in Picture-in-Picture</span>
          <SecondButton onclick={expandCustomPip}>
            {#snippet icon()}
              <MorphIcon icon={PictureInPicture2} size={15} strokeWidth={2} />
            {/snippet}
            Return to player
          </SecondButton>
        </div>
      {/if}
    {:else}
      <div class="stage-state">
        <span>Select an episode to begin playback.</span>
      </div>
    {/if}
  </section>

  <section class="player-episodes-section" aria-label="Episodes">
    <div class="player-episodes-head">
      <h2 class="player-episodes-title">Episodes</h2>

      <div class="player-episodes-actions">
        <div class="player-season-wrap">
          {#if player.seasons.length > 1}
            <button
              type="button"
              class="player-season-btn"
              aria-expanded={seasonMenuOpen}
              onclick={() => {
                seasonMenuOpen = !seasonMenuOpen;
              }}
            >
              <span>{seasonLabel}</span>
              <svg
                class="player-season-chevron"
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
              <div class="player-season-menu" role="listbox">
                {#each player.seasons as season, sIdx (season.id)}
                  <button
                    type="button"
                    role="option"
                    aria-selected={sIdx === activeSeasonIndex}
                    class="player-season-option"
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
              class="player-season-btn"
              aria-expanded={seasonMenuOpen}
              onclick={() => {
                seasonMenuOpen = !seasonMenuOpen;
              }}
            >
              <span>Arc: {activeArc.name}</span>
              <svg
                class="player-season-chevron"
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
              <div class="player-season-menu is-arc-menu" role="listbox">
                {#each player.arcs as arc, aIdx (arc.index)}
                  <button
                    type="button"
                    role="option"
                    aria-selected={aIdx === selectedArcIndex}
                    class="player-season-option is-arc-option"
                    class:is-active={aIdx === selectedArcIndex}
                    onclick={() => {
                      selectedArcIndex = aIdx;
                      seasonMenuOpen = false;
                    }}
                  >
                    <span class="player-arc-name">Arc {arc.index}: {arc.name}</span>
                    <span class="player-arc-range">{arc.from}–{arc.to}</span>
                  </button>
                {/each}
              </div>
            {/if}
          {:else}
            <span class="player-season-static">{seasonLabel}</span>
          {/if}
        </div>
      </div>
    </div>

    {#if episodes.length > 0}
      <div class="player-episodes-list">
        {#each displayedEpisodes as { ep, index } (ep.id ?? ep.ordinal ?? index)}
          {@const epDesc = ep.description || descriptionText}
          <button
            type="button"
            class="player-ep-row"
            class:is-active={index === player.episodeIndex}
            onclick={() => {
              selectEpisode(index);
              scrollToPlayer();
            }}
          >
            <span class="player-ep-num">{ep.ordinal ?? index + 1}</span>

            <div class="player-ep-thumb">
              {#if ep.preview || backdropUrl}
                <img
                  src={ep.preview || backdropUrl}
                  alt={ep.name || `Episode ${ep.ordinal ?? index + 1}`}
                  class="player-ep-thumb-img"
                  loading="lazy"
                  decoding="async"
                />
              {/if}
            </div>

            <div class="player-ep-body">
              <div class="player-ep-title">{ep.name || `Episode ${ep.ordinal ?? index + 1}`}</div>
              {#if epDesc}
                <div class="player-ep-desc">{epDesc}</div>
              {/if}
            </div>

            <span class="player-ep-duration">{formatDurationMin(ep.duration)}</span>
          </button>
        {/each}
      </div>
    {/if}
  </section>
</main>

<style>
  .figma-player-page {
    width: 100%;
    min-height: 100vh;
    background: #040404;
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
  }

  .player-stage-section {
    position: relative;
    width: 100%;
    height: clamp(420px, 82vh, 892px);
    background: #000000;
    overflow: hidden;
  }

  .player-top-drag {
    position: absolute;
    top: 0;
    left: 64px;
    right: 64px;
    height: 36px;
    z-index: 10;
    --wails-draggable: drag;
  }

  .player-back-btn {
    position: absolute;
    top: 15px;
    left: clamp(16px, 1.5vw, 28px);
    z-index: 12;
    width: 32px;
    height: 32px;
    border: none;
    background: transparent;
    color: rgba(255, 255, 255, 0.72);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    --wails-draggable: no-drag;
    transition: color 300ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .player-back-btn:hover {
    color: #ffffff;
  }

  .player-inline-slot {
    width: 100%;
    height: 100%;
  }

  .player-inline-slot.is-hidden {
    opacity: 0;
    pointer-events: none;
  }

  .stage-state {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 16px;
    background: #040404;
    color: rgba(255, 255, 255, 0.78);
    font-size: 15px;
  }

  .error-text {
    margin: 0;
    max-width: 460px;
    text-align: center;
    color: rgba(255, 255, 255, 0.85);
  }

  .spinner {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    border: 2.5px solid rgba(255, 255, 255, 0.16);
    border-top-color: #ffffff;
    animation: spin 0.75s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .player-episodes-section {
    padding: clamp(18px, 1.6vw, 28px) 0 clamp(24px, 2.4vw, 36px);
  }

  .player-episodes-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 clamp(20px, 2vw, 32px);
    margin-bottom: clamp(14px, 1.3vw, 22px);
  }

  .player-episodes-title {
    margin: 0;
    color: #ffffff;
    font-weight: 700;
    font-size: clamp(20px, 1.66vw, 32px);
    line-height: 1.15;
    letter-spacing: -0.015em;
  }

  .player-episodes-actions {
    display: flex;
    align-items: center;
    gap: clamp(14px, 1.4vw, 24px);
  }

  .player-season-wrap {
    position: relative;
  }

  .player-season-btn {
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
    transition: opacity 280ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .player-season-btn:hover {
    opacity: 0.82;
  }

  .player-season-chevron {
    transition: transform 280ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .player-season-chevron.is-open {
    transform: rotate(180deg);
  }

  .player-season-static {
    color: #ffffff;
    font-weight: 700;
    font-size: clamp(16px, 1.45vw, 28px);
  }

  .player-season-menu {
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

  .player-season-menu::-webkit-scrollbar {
    display: none;
  }

  .player-season-menu.is-arc-menu {
    min-width: 310px;
    max-width: min(440px, 85vw);
  }

  .player-season-option {
    border: none;
    background: transparent;
    color: rgba(255, 255, 255, 0.8);
    font-family: 'SF Pro', sans-serif;
    font-size: 14px;
    text-align: left;
    padding: 10px 14px;
    cursor: pointer;
    transition: background 240ms ease, color 240ms ease;
  }

  .player-season-option.is-arc-option {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }

  .player-arc-name {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .player-arc-range {
    flex-shrink: 0;
    font-size: 12px;
    color: rgba(255, 255, 255, 0.42);
    font-variant-numeric: tabular-nums;
  }

  .player-season-option:hover,
  .player-season-option.is-active {
    background: rgba(255, 255, 255, 0.08);
    color: #ffffff;
  }

  .player-episodes-list {
    display: flex;
    flex-direction: column;
    gap: 0;
  }

  .player-ep-row {
    width: 100%;
    border: none;
    border-radius: 0;
    background: transparent;
    padding: clamp(12px, 1vw, 18px) clamp(20px, 2vw, 32px);
    display: grid;
    grid-template-columns: clamp(32px, 3.2vw, 56px) clamp(136px, 11.2vw, 210px) minmax(0, 1fr) auto;
    align-items: center;
    gap: clamp(12px, 1.2vw, 22px);
    font-family: 'SF Pro', sans-serif;
    text-align: left;
    cursor: pointer;
    transition: background 320ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .player-ep-row.is-active {
    background: rgba(12, 12, 12, 1);
  }

  .player-ep-row:hover {
    background: rgba(255, 255, 255, 0.05);
  }

  .player-ep-num {
    color: rgba(255, 255, 255, 0.7);
    font-weight: 600;
    font-size: clamp(17px, 1.5vw, 28px);
    text-align: center;
  }

  .player-ep-thumb {
    width: 100%;
    aspect-ratio: 210 / 127;
    background: #141414;
    overflow: hidden;
  }

  .player-ep-thumb-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .player-ep-body {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: clamp(4px, 0.4vw, 7px);
  }

  .player-ep-title {
    color: rgba(255, 255, 255, 0.92);
    font-weight: 600;
    font-size: clamp(14px, 1.15vw, 22px);
    line-height: 1.2;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .player-ep-desc {
    color: rgba(255, 255, 255, 0.58);
    font-weight: 400;
    font-size: clamp(12px, 1vw, 19px);
    line-height: 1.32;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .player-ep-duration {
    color: rgba(255, 255, 255, 0.8);
    font-weight: 400;
    font-size: clamp(13px, 1.08vw, 21px);
    white-space: nowrap;
    align-self: flex-start;
    padding-top: 4px;
  }
</style>
