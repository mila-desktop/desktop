export const search = $state({
  open: false,
  active: false,
  expanded: false,
  query: '',
  filtersOpen: false
});

export function openSearch(options?: { filters?: boolean; expanded?: boolean }): void {
  if (search.open) {
    if (options?.expanded !== undefined) {
      search.expanded = options.expanded;
    }
    if (options?.filters !== undefined) {
      search.filtersOpen = options.filters;
    }
    return;
  }
  search.filtersOpen = options?.filters ?? false;
  search.expanded = options?.expanded ?? false;
  search.open = true;
  search.active = true;
}

export function expandSearch(): void {
  search.open = true;
  search.active = true;
  search.expanded = true;
}

export function collapseSearch(): void {
  search.expanded = false;
}

export function closeSearch(): void {
  search.open = false;
  search.active = false;
  search.expanded = false;
  search.query = '';
  search.filtersOpen = false;
}
