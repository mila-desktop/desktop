<script lang="ts">
  import { watchHistory, type WatchHistoryEntry } from '../../../app/history.svelte';
  import { openWatch } from '../../../app/player.svelte';

  let rowEl = $state<HTMLDivElement | null>(null);
  let brokenPoster = $state<Record<string, boolean>>({});

  const items = $derived(
    watchHistory.entries
      .filter((e) => Boolean(e.title))
      .slice(0, 12)
  );

  function progressPct(entry: WatchHistoryEntry): number {
    if (entry.duration > 0 && entry.currentTime > 0) {
      return Math.min(100, Math.max(3, (entry.currentTime / entry.duration) * 100));
    }
    if (entry.totalEpisodes && entry.totalEpisodes > 0 && entry.episodeOrdinal > 0) {
      return Math.min(100, Math.max(5, (entry.episodeOrdinal / entry.totalEpisodes) * 100));
    }
    return 6;
  }

  function formatMeta(entry: WatchHistoryEntry): string {
    const ep = `Ep ${entry.episodeOrdinal || entry.episodeIndex + 1}`;
    if (entry.duration > 60 && entry.currentTime > 0 && entry.duration > entry.currentTime) {
      const leftMin = Math.max(1, Math.round((entry.duration - entry.currentTime) / 60));
      return `${ep} · ${leftMin}m left`;
    }
    return ep;
  }

  function resumeItem(entry: WatchHistoryEntry) {
    void openWatch(
      {
        title: entry.title,
        shikiId: entry.shikiId && entry.shikiId > 0 ? entry.shikiId : undefined,
        releaseAlias: entry.releaseAlias,
        searchQueries: entry.searchQueries
      },
      {
        episodeOrdinal: entry.episodeOrdinal,
        episodeIndex: entry.episodeIndex,
        resumeTime: entry.currentTime > 5 ? entry.currentTime : undefined,
        targetPage: 'player',
        directPlayer: true,
        autoPlay: true
      }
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
  <section class="cw-row-section">
    <h2 class="cw-row-title">Continue Watching</h2>

    <div class="cw-row-track" bind:this={rowEl} onwheel={handleWheel}>
      {#each items as entry (entry.id)}
        {@const pct = progressPct(entry)}
        <button
          type="button"
          class="cw-card"
          aria-label={`Resume ${entry.title}`}
          onclick={() => resumeItem(entry)}
        >
          {#if entry.poster && !brokenPoster[entry.id]}
            <img
              src={entry.poster}
              alt={entry.title}
              class="cw-card-img"
              style={entry.posterPosition ? `object-position: ${entry.posterPosition};` : undefined}
              loading="lazy"
              decoding="async"
              onerror={() => {
                brokenPoster = { ...brokenPoster, [entry.id]: true };
              }}
            />
          {/if}

          <div class="cw-card-scrim" aria-hidden="true"></div>

          <div class="cw-card-info">
            <div class="cw-card-title">{entry.title}</div>
            <div class="cw-card-meta">{formatMeta(entry)}</div>
          </div>

          <div class="cw-progress-track" aria-hidden="true">
            <div class="cw-progress-fill" style="width: {pct}%;"></div>
          </div>
        </button>
      {/each}
    </div>
  </section>
{/if}

<style>
  .cw-row-section {
    position: relative;
    z-index: 4;
    padding: 0 clamp(20px, 2vw, 32px) clamp(18px, 1.6vw, 28px);
    font-family: 'SF Pro', sans-serif;
  }

  .cw-row-title {
    margin: 0 0 clamp(8px, 0.72vw, 12px);
    color: rgba(255, 255, 255, 1);
    font-family: 'SF Pro', sans-serif;
    font-weight: 600;
    font-size: clamp(19px, 1.6vw, 30px);
    line-height: 1.15;
    letter-spacing: -0.015em;
  }

  .cw-row-track {
    display: flex;
    gap: clamp(8px, 0.58vw, 11px);
    overflow-x: auto;
    overflow-y: hidden;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }

  .cw-row-track::-webkit-scrollbar {
    width: 0;
    height: 0;
    display: none;
  }

  .cw-card {
    position: relative;
    display: block;
    flex: 0 0 clamp(250px, 18vw, 330px);
    aspect-ratio: 315 / 187;
    border-radius: 0;
    overflow: hidden;
    isolation: isolate;
    transform: translateZ(0);
    background: #141414;
    border: none;
    padding: 0;
    margin: 0;
    cursor: pointer;
    text-align: left;
  }

  .cw-card-img {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .cw-card-scrim {
    position: absolute;
    inset: -4px;
    z-index: 1;
    background: linear-gradient(
      180deg,
      rgba(0, 0, 0, 0) 32%,
      rgba(4, 4, 4, 0.74) 74%,
      rgba(4, 4, 4, 0.96) 100%
    );
    opacity: 0;
    pointer-events: none;
    transition: opacity 360ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .cw-card:hover .cw-card-scrim,
  .cw-card:focus-visible .cw-card-scrim {
    opacity: 1;
  }

  .cw-card-info {
    position: absolute;
    left: clamp(10px, 0.8vw, 14px);
    right: clamp(10px, 0.8vw, 14px);
    bottom: clamp(10px, 0.85vw, 14px);
    z-index: 2;
    display: flex;
    flex-direction: column;
    gap: 2px;
    opacity: 0;
    transform: translateY(6px);
    transition:
      opacity 340ms cubic-bezier(0.22, 1, 0.36, 1),
      transform 380ms cubic-bezier(0.22, 1, 0.36, 1);
    pointer-events: none;
  }

  .cw-card:hover .cw-card-info,
  .cw-card:focus-visible .cw-card-info {
    opacity: 1;
    transform: translateY(0);
  }

  .cw-card-title {
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
    font-size: clamp(13.5px, 1.05vw, 18px);
    font-weight: 600;
    line-height: 1.2;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .cw-card-meta {
    color: rgba(255, 255, 255, 0.62);
    font-family: 'SF Pro', sans-serif;
    font-size: clamp(11px, 0.82vw, 14px);
    font-weight: 400;
    line-height: 1.2;
  }

  .cw-progress-track {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    height: 3px;
    z-index: 3;
    background: rgba(255, 255, 255, 0.22);
    pointer-events: none;
  }

  .cw-progress-fill {
    height: 100%;
    background: #e6e6e6;
  }
</style>
