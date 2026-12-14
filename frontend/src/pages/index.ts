import type { Component } from 'svelte';

import Home from './home/Home.svelte';
import LibraryPage from './library/Library.svelte';
import News from './news/News.svelte';
import WatchTogether from './watch-together/WatchTogether.svelte';
import { createLazyModuleLoader } from '../api/providers/lazy';

export type PageId =
  | 'home'
  | 'library'
  | 'news'
  | 'watch-together'
  | 'watch-together-player'
  | 'anime'
  | 'player';

export interface PageDef {
  id: PageId;
  name: string;
  component: Component;
}

export const pages: PageDef[] = [
  { id: 'home', name: 'Home', component: Home },
  { id: 'library', name: 'Library', component: LibraryPage },
  { id: 'news', name: 'News', component: News },
  { id: 'watch-together', name: 'Watch Together', component: WatchTogether }
];

export const loadAnimePage = createLazyModuleLoader(() => import('./anime/AnimePage.svelte').then((m) => m.default));
export const loadPlayerPage = createLazyModuleLoader(() => import('./anime/PlayerPage.svelte').then((m) => m.default));
export const loadWatchTogetherPlayerPage = createLazyModuleLoader(() =>
  import('./watch-together/WatchTogetherPlayerPage.svelte').then((m) => m.default)
);

export const defaultPage: PageId = 'home';

export function getPage(aId: PageId): PageDef {
  return pages.find((p) => p.id === aId) ?? pages[0];
}
