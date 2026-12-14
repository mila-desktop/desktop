export const search = $state({ open: false, active: false, query: '', filtersOpen: false });

export function openSearch(options?: { filters?: boolean }): void {
  if (search.open) {
    if (options?.filters !== undefined) {
      search.filtersOpen = options.filters;
    }
    return;
  }
  search.filtersOpen = options?.filters ?? true;
  search.open = true;
  search.active = true;
}

export function closeSearch(): void {
  search.open = false;
  search.active = false;
  search.query = '';
  search.filtersOpen = false;
}
