import { formatTimeCompact, type WatchHistoryEntry } from './history.svelte';
import type { LibraryItem, LibraryListKind } from './library.svelte';
import type { MyListCardItem } from '../pages/library/MyListRow.svelte';

export function buildMyListCards(
  items: readonly LibraryItem[],
  kindList: readonly LibraryListKind[]
): MyListCardItem[] {
  const seen = new Set<string>();
  return [...items]
    .filter((item) => kindList.some((k) => item.lists.includes(k)))
    .sort((a, b) => (b.updatedAt ?? 0) - (a.updatedAt ?? 0))
    .filter((item) => {
      if (seen.has(item.id)) return false;
      seen.add(item.id);
      return true;
    })
    .map((item) => ({
      id: `${kindList[0]}-${item.id}`,
      shikiId: item.shikiId,
      releaseAlias: item.releaseAlias,
      searchQueries: item.searchQueries,
      title: item.title,
      poster: item.poster,
      posterPosition: item.posterPosition,
      score: item.score,
      tags: item.tags
    }));
}

export function buildHistoryCards(entries: readonly WatchHistoryEntry[]): MyListCardItem[] {
  return [...entries]
    .sort((a, b) => (b.updatedAt ?? 0) - (a.updatedAt ?? 0))
    .map((entry) => {
      const epTag = entry.totalEpisodes
        ? `Ep ${entry.episodeOrdinal}/${entry.totalEpisodes}`
        : `Ep ${entry.episodeOrdinal}`;
      const progressTag =
        entry.currentTime >= 5 ? `${epTag} · ${formatTimeCompact(entry.currentTime)}` : epTag;
      const baseTags = entry.tags.filter((tag) => !/^\d+\s*ep$/i.test(tag));

      return {
        id: `hist-${entry.id}`,
        shikiId: entry.shikiId ?? 0,
        releaseAlias: entry.releaseAlias,
        searchQueries: entry.searchQueries,
        title: entry.title,
        poster: entry.poster,
        posterPosition: entry.posterPosition,
        score: entry.score,
        tags: [progressTag, ...baseTags].slice(0, 4),
        episodeOrdinal: entry.episodeOrdinal,
        episodeIndex: entry.episodeIndex,
        resumeTime: entry.currentTime
      };
    });
}
