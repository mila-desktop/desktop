<script lang="ts">
  import { onMount } from 'svelte';
  import MyListRow from './MyListRow.svelte';
  import { watchHistory } from '../../app/history.svelte';
  import { enrichLibraryArtwork, localLibrary } from '../../app/library.svelte';
  import { buildHistoryCards, buildMyListCards } from '../../app/myListFeeds';

  onMount(() => {
    void enrichLibraryArtwork();
  });

  const likesItems = $derived(buildMyListCards(localLibrary.items, ['likes']));
  const savedItems = $derived(buildMyListCards(localLibrary.items, ['watch_later', 'favorites']));
  const historyItems = $derived(buildHistoryCards(watchHistory.entries));
</script>

<main class="main-wrapper figma-mylist">
  <MyListRow title="Likes" emptyText="No liked anime yet." items={likesItems} />
  <MyListRow title="Saved" emptyText="No saved anime yet." items={savedItems} />
  <MyListRow title="History" emptyText="Your watch history is empty." items={historyItems} />
</main>

<style>
  .figma-mylist {
    width: 100%;
    min-height: 100vh;
    padding-top: clamp(64px, 4.4vw, 82px);
    background: linear-gradient(180deg, rgba(4, 4, 4, 1) 0%, rgba(14, 14, 14, 1) 100%);
    font-family: 'SF Pro', sans-serif;
  }
</style>
