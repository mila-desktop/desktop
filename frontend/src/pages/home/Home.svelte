<script lang="ts">
  import { onMount } from 'svelte';
  import Hero from './hero/Hero.svelte';
  import ContinueWatchingRow from './components/ContinueWatchingRow.svelte';
  import FigmaRow, { type FigmaRowItem } from './components/FigmaRow.svelte';
  import OnlyOnMila, { type OnlyOnMilaItem } from './components/OnlyOnMila.svelte';
  import { getCachedHomeFeeds, loadHomeFeeds } from '../../api/anime';

  const initial = getCachedHomeFeeds();
  let popularItems = $state<FigmaRowItem[]>(buildPopularItems(initial));
  let releaseItems = $state<FigmaRowItem[]>(buildReleaseItems(initial));
  let onlyOnMilaItems = $state<OnlyOnMilaItem[]>(buildOnlyOnMilaItems(initial));

  function buildPopularItems(feeds: ReturnType<typeof getCachedHomeFeeds>): FigmaRowItem[] {
    if (!feeds) return [];
    const seen = new Set<string>();
    const out: FigmaRowItem[] = [];
    for (const item of [...feeds.recommendations, ...feeds.releases]) {
      if (out.length >= 12) break;
      const key = item.shikiId ? `s:${item.shikiId}` : item.id;
      if (seen.has(key)) continue;
      seen.add(key);
      out.push({
        id: `pop-${item.id}`,
        shikiId: item.shikiId,
        releaseAlias: item.releaseAlias,
        searchQueries: item.searchQueries,
        title: item.title,
        titleLogo: item.titleLogo,
        poster: item.poster,
        backdrop: item.backdrop,
        fallbackPoster: item.fallbackPoster,
        badgeText: item.badgeText,
        isTop10: item.isTop10
      });
    }
    return out;
  }

  function buildReleaseItems(feeds: ReturnType<typeof getCachedHomeFeeds>): FigmaRowItem[] {
    if (!feeds) return [];
    return feeds.releases.map((item) => ({
      id: `rel-${item.id}`,
      shikiId: item.shikiId,
      releaseAlias: item.releaseAlias,
      searchQueries: item.searchQueries,
      title: item.title,
      titleLogo: item.titleLogo,
      poster: item.poster,
      backdrop: item.backdrop,
      fallbackPoster: item.fallbackPoster,
      badgeText: item.badgeText ?? 'NEW EPISODES',
      isTop10: item.isTop10
    }));
  }

  function buildOnlyOnMilaItems(feeds: ReturnType<typeof getCachedHomeFeeds>): OnlyOnMilaItem[] {
    if (!feeds) return [];
    const out: OnlyOnMilaItem[] = [];
    const seen = new Set<string>();
    for (const s of feeds.spotlight) {
      if (out.length >= 25) break;
      const key = `s:${s.shikiId}`;
      if (seen.has(key) || !s.poster) continue;
      seen.add(key);
      out.push({
        id: `only-spot-${s.shikiId}`,
        shikiId: s.shikiId,
        releaseAlias: s.releaseAlias,
        searchQueries: s.searchQueries,
        title: s.title,
        description: s.description,
        poster: s.poster,
        backdrop: s.bg || s.previews?.[0] || s.poster,
        score: s.score,
        tags: s.metaTags
      });
    }
    for (const item of [...feeds.recommendations, ...feeds.releases]) {
      if (out.length >= 25) break;
      const key = item.shikiId ? `s:${item.shikiId}` : item.id;
      if (seen.has(key) || !item.poster) continue;
      seen.add(key);
      out.push({
        id: `only-${item.id}`,
        shikiId: item.shikiId,
        releaseAlias: item.releaseAlias,
        searchQueries: item.searchQueries,
        title: item.title,
        poster: item.poster,
        backdrop: item.backdrop,
        fallbackPoster: item.fallbackPoster,
        score: item.score,
        tags: item.tags
      });
    }
    return out;
  }

  onMount(async () => {
    const feeds = await loadHomeFeeds();
    if (!feeds || feeds === initial) return;
    popularItems = buildPopularItems(feeds);
    releaseItems = buildReleaseItems(feeds);
    onlyOnMilaItems = buildOnlyOnMilaItems(feeds);
  });
</script>

<main class="main-wrapper figma-home">
  <Hero />
  <div class="figma-home-rows">
    <ContinueWatchingRow />
    <FigmaRow title="Popular In Mila" items={popularItems} />
    <FigmaRow title="New Releases" items={releaseItems} />
  </div>
  <OnlyOnMila items={onlyOnMilaItems} />
</main>

<style>
  .figma-home {
    width: 100%;
    background: #040404;
    font-family: 'SF Pro', sans-serif;
  }

  .figma-home-rows {
    position: relative;
    z-index: 4;
    margin-top: calc(-1 * clamp(8px, 1.2vh, 18px));
    padding-bottom: 0;
    background: linear-gradient(180deg, rgba(4, 4, 4, 0) 0%, #040404 34px);
  }
</style>
