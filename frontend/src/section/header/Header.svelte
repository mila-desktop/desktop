<script lang="ts">
  import { tick } from "svelte";
  import { Bell, Search, Settings } from "lucide";
  import { MorphIcon } from "morphicons/svelte";
  import MilaLogo from "../../themes/MilaLogo.svelte";
  import SocialButton from "../../marlakit/button/SocialButton.svelte";
  import { pages, type PageId } from "../../pages";
  import { router, navigate } from "../../app/router.svelte";
  import { auth, initAuth, loginWithGoogle } from "../../app/auth.svelte";
  import { connectWatchTogether, watchTogetherState } from "../../app/watchTogether.svelte";
  import FriendsPopup from "../friends/FriendsPopup.svelte";
  import RoomInvitePopup from "../friends/RoomInvitePopup.svelte";
  import { t } from "../../app/i18n.svelte";
  import { closeSearch, expandSearch, openSearch, search } from "../../app/search.svelte";
  import { searchGroupedAnime, type SearchGroupItem } from "../../api/anime";
  import { openWatch } from "../../app/player.svelte";

  interface Props {
    hidden?: boolean;
    scrolled?: boolean;
  }

  let { hidden = false, scrolled = false }: Props = $props();
  const isHidden = $derived(hidden);

  let avatarBroken = $state(false);

  $effect(() => {
    void initAuth();
  });

  $effect(() => {
    if (auth.user && !watchTogetherState.connected && !watchTogetherState.connecting) {
      void connectWatchTogether();
    }
  });

  $effect(() => {
    if (auth.user?.avatar_url) {
      avatarBroken = false;
    }
  });

  function handleGoogleLogin() {
    void loginWithGoogle();
  }

  const navOrder: PageId[] = ["home", "news", "library"];
  const orderedTabs = $derived(
    navOrder
      .map((id) => pages.find((p) => p.id === id))
      .filter((p): p is (typeof pages)[number] => Boolean(p))
  );

  const navLabels: Record<string, string> = {
    home: "nav.home",
    library: "nav.library",
    news: "nav.news",
    "watch-together": "nav.watchTogether"
  };

  const userDisplayName = $derived(
    auth.user?.name?.trim() || auth.user?.email?.split("@")[0] || t("header.account")
  );
  const userInitial = $derived(userDisplayName.slice(0, 1).toUpperCase());

  let inlineSearchEl = $state<HTMLDivElement | null>(null);
  let inlineInputEl = $state<HTMLInputElement | null>(null);
  let quickResults = $state<SearchGroupItem[]>([]);
  let quickLoading = $state(false);
  let quickTimer: ReturnType<typeof setTimeout> | null = null;
  let quickAbort: AbortController | null = null;

  const isInlineOpen = $derived(search.open && !search.expanded);

  $effect(() => {
    if (isInlineOpen) {
      void tick().then(() => {
        inlineInputEl?.focus();
      });
    } else {
      if (quickAbort) {
        quickAbort.abort();
        quickAbort = null;
      }
      if (quickTimer) {
        clearTimeout(quickTimer);
        quickTimer = null;
      }
      quickLoading = false;
    }
  });

  $effect(() => {
    if (!isInlineOpen) return;
    const q = search.query.trim();
    if (quickTimer) clearTimeout(quickTimer);
    if (q.length < 2) {
      if (quickAbort) {
        quickAbort.abort();
        quickAbort = null;
      }
      quickResults = [];
      quickLoading = false;
      return;
    }

    quickTimer = setTimeout(async () => {
      if (quickAbort) quickAbort.abort();
      const ctrl = new AbortController();
      quickAbort = ctrl;
      quickLoading = true;
      try {
        const res = await searchGroupedAnime(q, { signal: ctrl.signal });
        if (!ctrl.signal.aborted) {
          quickResults = res.slice(0, 6);
        }
      } catch {
        if (!ctrl.signal.aborted) quickResults = [];
      } finally {
        if (quickAbort === ctrl) {
          quickLoading = false;
          quickAbort = null;
        }
      }
    }, 200);

    return () => {
      if (quickTimer) {
        clearTimeout(quickTimer);
        quickTimer = null;
      }
    };
  });

  function openQuickItem(item: SearchGroupItem) {
    closeSearch();
    void openWatch(
      {
        title: item.title,
        shikiId: item.shikiId && item.shikiId > 0 ? item.shikiId : undefined,
        releaseAlias: item.releaseAlias,
        searchQueries: item.searchQueries
      },
      { targetPage: "anime", autoPlay: false }
    );
  }

  function handleInlineKeydown(e: KeyboardEvent) {
    if (e.key === "Escape") {
      e.preventDefault();
      closeSearch();
    } else if (e.key === "Enter" || e.key === "ArrowDown") {
      e.preventDefault();
      expandSearch();
    }
  }

  function handleWindowPointerDown(e: PointerEvent) {
    if (!isInlineOpen) return;
    const target = e.target as Node | null;
    if (inlineSearchEl && target && inlineSearchEl.contains(target)) return;
    closeSearch();
  }
</script>

<svelte:window onpointerdown={handleWindowPointerDown} />

<header class="header" class:is-hidden={isHidden} class:is-scrolled={scrolled}>
  <div class="header-left">
    <button
      type="button"
      class="logo-btn"
      aria-label="Mila"
      onclick={() => navigate("home")}
    >
      <MilaLogo tight class="logo-img" />
    </button>

    <nav class="nav-tabs" aria-label="Primary navigation">
      {#each orderedTabs as tab (tab.id)}
        {@const tabTitle = t(navLabels[tab.id] ?? tab.name)}
        <button
          type="button"
          class="tab-btn"
          class:active={router.current === tab.id}
          onclick={() => navigate(tab.id)}
          title={tabTitle}
          aria-label={tabTitle}
        >
          <span class="tab-name">{tabTitle}</span>
        </button>
      {/each}
    </nav>
  </div>

  <div class="header-right">
    <div class="auth-slot">
      {#if auth.user}
        <div class="auth-static">
          <span class="auth-user-name">{userDisplayName}</span>
          {#if auth.user?.avatar_url && !avatarBroken}
            <img
              class="auth-avatar"
              src={auth.user.avatar_url}
              alt={userDisplayName}
              referrerpolicy="no-referrer"
              onerror={() => (avatarBroken = true)}
            />
          {:else}
            <span class="auth-avatar auth-avatar-fallback">
              {userInitial}
            </span>
          {/if}
        </div>
      {:else}
        <SocialButton loading={auth.loading} onclick={handleGoogleLogin}>
          {#snippet icon()}
            <svg class="google-icon" width="17" height="17" viewBox="0 0 18 18">
              <path
                fill="#4285F4"
                d="M17.64 9.2c0-.637-.057-1.251-.164-1.84H9v3.481h4.844c-.209 1.125-.843 2.078-1.796 2.717v2.258h2.908c1.702-1.567 2.684-3.874 2.684-6.616z"
              />
              <path
                fill="#34A853"
                d="M9 18c2.43 0 4.467-.806 5.956-2.184l-2.908-2.258c-.806.54-1.837.86-3.048.86-2.344 0-4.328-1.584-5.036-3.711H.957v2.332C2.438 15.983 5.482 18 9 18z"
              />
              <path
                fill="#FBBC05"
                d="M3.964 10.707c-.18-.54-.282-1.117-.282-1.707s.102-1.167.282-1.707V4.961H.957C.347 6.175 0 7.55 0 9s.347 2.825.957 4.039l3.007-2.332z"
              />
              <path
                fill="#EA4335"
                d="M9 3.58c1.321 0 2.508.454 3.44 1.345l2.582-2.58C13.463.891 11.426 0 9 0 5.482 0 2.438 2.017.957 4.961L3.964 7.293C4.672 5.166 6.656 3.58 9 3.58z"
              />
            </svg>
          {/snippet}
          {t("header.signInGoogle")}
        </SocialButton>
      {/if}
    </div>

    <div class="header-actions">
      <div class="inline-search" class:is-open={isInlineOpen} bind:this={inlineSearchEl}>
        <button
          type="button"
          class="icon-btn search-trigger"
          aria-label={t("header.filters")}
          onclick={() => {
            if (isInlineOpen) {
              inlineInputEl?.focus();
            } else {
              openSearch({ expanded: false });
            }
          }}
        >
          <MorphIcon icon={Search} size={18} strokeWidth={1.75} />
        </button>

        <div class="inline-search-field">
          <input
            bind:this={inlineInputEl}
            bind:value={search.query}
            class="inline-search-input"
            type="text"
            spellcheck="false"
            autocomplete="off"
            placeholder="Search..."
            aria-label="Search anime"
            tabindex={isInlineOpen ? 0 : -1}
            onkeydown={handleInlineKeydown}
          />
          <button
            type="button"
            class="inline-search-expand"
            title="Expand search"
            aria-label="Expand search"
            tabindex={isInlineOpen ? 0 : -1}
            onclick={() => expandSearch()}
          >
            <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
              <path
                fill="currentColor"
                d="M15 3h6v6h-2V6.41l-4.29 4.3-1.42-1.42L17.59 5H15V3zM9 21H3v-6h2v2.59l4.29-4.3 1.42 1.42L6.41 19H9v2z"
              />
            </svg>
          </button>
        </div>

        {#if isInlineOpen}
          <span class="inline-loader" class:is-active={quickLoading} aria-hidden="true"></span>
        {/if}

        {#if isInlineOpen && search.query.trim().length >= 2 && quickResults.length > 0}
          <div class="inline-dropdown">
            {#each quickResults as item (item.id)}
              <button
                type="button"
                class="inline-result-row"
                onclick={() => openQuickItem(item)}
              >
                {#if item.poster}
                  <img
                    class="inline-result-thumb"
                    src={item.poster}
                    alt={item.title}
                    loading="lazy"
                    decoding="async"
                  />
                {:else}
                  <div class="inline-result-thumb inline-result-thumb-empty"></div>
                {/if}
                <div class="inline-result-meta">
                  <div class="inline-result-title">{item.title}</div>
                  <div class="inline-result-sub">
                    {#if item.episodesTotal && item.episodesTotal > 0}
                      {item.episodesTotal} ep
                    {:else if item.year}
                      {item.year}
                    {/if}
                    {#if item.genres?.length}
                      {item.episodesTotal || item.year ? ' · ' : ''}{item.genres.slice(0, 2).join(' · ')}
                    {/if}
                  </div>
                </div>
              </button>
            {/each}
          </div>
        {/if}
      </div>

      <button type="button" class="icon-btn" aria-label={t("header.friends")}>
        <MorphIcon icon={Bell} size={18} strokeWidth={1.75} />
      </button>

      <button type="button" class="icon-btn" aria-label={t("header.settings")}>
        <MorphIcon icon={Settings} size={18} strokeWidth={1.75} />
      </button>
    </div>
  </div>
</header>

<FriendsPopup />
<RoomInvitePopup />

<style>
  .header {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    width: 100%;
    height: clamp(50px, 3.4vw, 66px);
    background: linear-gradient(180deg, rgba(0, 0, 0, 0.58) 0%, rgba(0, 0, 0, 0.2) 56%, rgba(0, 0, 0, 0) 100%);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 0 clamp(12px, 1.1vw, 18px) 0 clamp(20px, 2vw, 32px);
    box-sizing: border-box;
    --wails-draggable: drag;
    user-select: none;
    z-index: 50;
    transition:
      transform 0.36s cubic-bezier(0.22, 1, 0.36, 1),
      opacity 0.28s cubic-bezier(0.22, 1, 0.36, 1);
  }

  .header.is-hidden {
    transform: translate3d(0, -110%, 0);
    opacity: 0;
    pointer-events: none;
    --wails-draggable: no-drag;
  }

  .header-left {
    position: relative;
    z-index: 2;
    display: flex;
    align-items: center;
    gap: clamp(16px, 1.55vw, 28px);
    min-width: 0;
  }

  .logo-btn {
    display: inline-flex;
    align-items: center;
    justify-content: flex-start;
    width: clamp(54px, 3.8vw, 72px);
    height: clamp(22px, 1.6vw, 30px);
    padding: 0;
    margin: 0;
    border: none;
    background: transparent;
    overflow: hidden;
    cursor: pointer;
    flex-shrink: 0;
    --wails-draggable: no-drag;
    transition: opacity 320ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .logo-btn:hover {
    opacity: 0.82;
  }

  :global(.logo-img) {
    width: 100%;
    height: auto;
    display: block;
    flex-shrink: 0;
    pointer-events: none;
  }

  .nav-tabs {
    display: flex;
    align-items: center;
    gap: clamp(14px, 1.45vw, 24px);
    min-width: 0;
    --wails-draggable: no-drag;
  }

  .tab-btn {
    position: relative;
    background: transparent;
    border: none;
    padding: 6px 2px;
    margin: 0;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    color: rgba(213, 213, 213, 0.5);
    font-family: 'SF Pro', sans-serif;
    font-weight: 400;
    font-size: clamp(13.5px, 0.94vw, 18px);
    line-height: 1.1;
    letter-spacing: -0.01em;
    white-space: nowrap;
    transition: color 320ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .tab-btn:hover {
    color: rgba(213, 213, 213, 0.88);
  }

  .tab-btn.active {
    color: rgba(213, 213, 213, 1);
  }

  .header-right {
    position: relative;
    z-index: 2;
    display: flex;
    align-items: center;
    gap: clamp(8px, 0.7vw, 12px);
    flex-shrink: 0;
  }

  .auth-slot {
    display: inline-flex;
    align-items: center;
    --wails-draggable: no-drag;
  }

  .auth-slot :global(.marlakit-social-btn) {
    height: 32px;
    padding: 0 12px;
  }

  .google-icon {
    flex-shrink: 0;
  }

  .auth-static {
    display: inline-flex;
    align-items: center;
    gap: clamp(8px, 0.75vw, 13px);
    padding: 2px 0;
    color: rgba(215, 215, 215, 1);
  }

  .auth-user-name {
    max-width: 150px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: 'SF Pro', sans-serif;
    font-size: clamp(14px, 1.15vw, 22px);
    font-weight: 500;
    line-height: 1.1;
    letter-spacing: -0.015em;
  }

  .auth-avatar {
    width: clamp(28px, 2.13vw, 41px);
    height: clamp(28px, 2.13vw, 41px);
    border-radius: 50%;
    object-fit: cover;
    flex-shrink: 0;
  }

  .auth-avatar-fallback {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background: var(--mila-header-avatarBg, rgba(255, 255, 255, 0.14));
    color: var(--mila-header-avatarText, #ffffff);
    font-family: 'SF Pro', sans-serif;
    font-size: 13px;
    font-weight: 600;
  }

  .header-actions {
    display: inline-flex;
    align-items: center;
    gap: clamp(6px, 0.52vw, 10px);
    --wails-draggable: no-drag;
  }

  .icon-btn {
    position: relative;
    width: clamp(20px, 1.25vw, 24px);
    height: clamp(20px, 1.25vw, 24px);
    padding: 0;
    border: none;
    outline: none;
    background: transparent;
    color: rgba(215, 215, 215, 0.85);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: default;
    transition: color 320ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .icon-btn:hover {
    color: #ffffff;
    background: transparent;
  }

  .search-trigger {
    cursor: pointer;
    flex-shrink: 0;
  }

  .inline-search {
    position: relative;
    display: inline-flex;
    align-items: center;
    height: 30px;
    border-bottom: 1px solid transparent;
    transition: border-color 280ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .inline-search.is-open {
    border-bottom-color: rgba(255, 255, 255, 0.24);
  }

  .inline-search-field {
    width: 0;
    opacity: 0;
    overflow: hidden;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    pointer-events: none;
    transition:
      width 320ms cubic-bezier(0.22, 1, 0.36, 1),
      opacity 240ms cubic-bezier(0.22, 1, 0.36, 1),
      margin-left 320ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .inline-search.is-open .inline-search-field {
    width: clamp(175px, 16vw, 245px);
    opacity: 1;
    margin-left: 8px;
    pointer-events: auto;
  }

  .inline-search-input {
    width: 100%;
    min-width: 0;
    border: none;
    outline: none;
    background: transparent;
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
    font-size: 14px;
    font-weight: 400;
    letter-spacing: -0.01em;
    padding: 0;
    caret-color: #ffffff;
  }

  .inline-search-input::placeholder {
    color: rgba(255, 255, 255, 0.34);
  }

  .inline-search-expand {
    flex: 0 0 auto;
    width: 22px;
    height: 22px;
    padding: 0;
    border: none;
    border-radius: 0;
    background: transparent;
    color: rgba(255, 255, 255, 0.48);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: color 220ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .inline-search-expand:hover {
    color: #ffffff;
  }

  .inline-loader {
    position: absolute;
    left: 0;
    right: 0;
    bottom: -1px;
    height: 1px;
    overflow: hidden;
    opacity: 0;
    pointer-events: none;
    transition: opacity 200ms ease;
  }

  .inline-loader.is-active {
    opacity: 1;
  }

  .inline-loader::after {
    content: '';
    position: absolute;
    inset: 0;
    width: 42%;
    background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.85), transparent);
    animation: inline-loader-sweep 950ms cubic-bezier(0.4, 0, 0.2, 1) infinite;
  }

  @keyframes inline-loader-sweep {
    from {
      transform: translate3d(-110%, 0, 0);
    }
    to {
      transform: translate3d(260%, 0, 0);
    }
  }

  .inline-dropdown {
    position: absolute;
    top: calc(100% + 8px);
    right: 0;
    width: clamp(260px, 22vw, 330px);
    background: linear-gradient(180deg, rgba(4, 4, 4, 0.86) 0%, rgba(4, 4, 4, 0.72) 100%);
    display: flex;
    flex-direction: column;
    z-index: 120;
    animation: inline-drop-in 220ms cubic-bezier(0.22, 1, 0.36, 1) both;
  }

  @keyframes inline-drop-in {
    from {
      opacity: 0;
      transform: translate3d(0, -6px, 0);
    }
    to {
      opacity: 1;
      transform: translate3d(0, 0, 0);
    }
  }

  .inline-result-row {
    width: 100%;
    padding: 7px 10px;
    border: none;
    border-radius: 0;
    background: transparent;
    display: flex;
    align-items: center;
    gap: 10px;
    text-align: left;
    cursor: pointer;
    transition: background-color 200ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .inline-result-row:hover {
    background: rgba(255, 255, 255, 0.08);
  }

  .inline-result-thumb {
    width: 30px;
    height: 45px;
    object-fit: cover;
    flex-shrink: 0;
    display: block;
    background: rgba(255, 255, 255, 0.05);
  }

  .inline-result-thumb-empty {
    background: rgba(255, 255, 255, 0.06);
  }

  .inline-result-meta {
    min-width: 0;
    flex: 1 1 auto;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .inline-result-title {
    font-family: 'SF Pro', sans-serif;
    font-size: 13px;
    font-weight: 500;
    color: #ffffff;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .inline-result-sub {
    font-family: 'SF Pro', sans-serif;
    font-size: 11px;
    color: rgba(255, 255, 255, 0.56);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  @media (max-width: 960px) {
    .auth-user-name {
      max-width: 100px;
    }
  }
</style>
