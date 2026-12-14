import { getWailsMilaBridge } from '../api/bridge';

export interface DiscordWatchState {
  title: string;
  episodeOrdinal: number;
  episodeName?: string;
  largeImage?: string;
  imageCandidates?: Array<string | undefined>;
  shikiId?: number;
  releaseAlias?: string;
  playing: boolean;
  currentTime: number;
  duration: number;
}

const DOWNLOAD_URL = 'https://github.com/mila-desktop/desktop/releases/latest';
const WATCH_REDIRECT_BASE = 'https://mila-desktop.github.io/watch';

let lastSignature = '';
let lastSentMs = 0;
let lastPositionSec = 0;

function unwrapProxyUrl(raw: string): string {
  const trimmed = raw.trim();
  if (!trimmed) return '';
  if (trimmed.includes('/ext/image?') || trimmed.includes('/ext/proxy?')) {
    try {
      const parsed = new URL(trimmed, 'http://localhost');
      const inner = parsed.searchParams.get('url');
      if (inner && (inner.startsWith('https://') || inner.startsWith('http://'))) {
        return inner;
      }
    } catch {
      return '';
    }
  }
  return trimmed;
}

const DISCORD_BLOCKED_HOSTS = /(^|\.)(anilibria\.top|aniliberty\.top|anilibria\.tv)$/i;

function pickDiscordImage(...candidates: Array<string | undefined>): string {
  let fallback = '';
  for (const raw of candidates) {
    if (!raw) continue;
    const u = unwrapProxyUrl(raw);
    if (!u.startsWith('https://') && !u.startsWith('http://')) continue;
    try {
      const host = new URL(u).hostname;
      if (DISCORD_BLOCKED_HOSTS.test(host)) {
        if (!fallback) fallback = u;
        continue;
      }
      return u;
    } catch {
      continue;
    }
  }
  return fallback;
}

function buildWatchUrl(state: DiscordWatchState): string {
  const params = new URLSearchParams();
  if (state.shikiId && state.shikiId > 0) params.set('shiki', String(state.shikiId));
  if (state.releaseAlias) params.set('alias', state.releaseAlias);
  if (state.episodeOrdinal > 0) params.set('ep', String(state.episodeOrdinal));
  if (state.title) params.set('title', state.title);
  const qs = params.toString();
  return qs ? `${WATCH_REDIRECT_BASE}?${qs}` : DOWNLOAD_URL;
}

function formatEpisodeLine(ordinal: number, name?: string): string {
  const cleanName = (name ?? '').trim();
  if (!cleanName || /^episode\s+\d+$/i.test(cleanName)) {
    return `Episode ${ordinal}`;
  }
  return `Ep ${ordinal} · ${cleanName}`;
}

export function syncDiscordPresence(state: DiscordWatchState, force = false): void {
  const bridge = getWailsMilaBridge();
  if (typeof bridge?.SetDiscordPresence !== 'function') return;

  const title = state.title.trim();
  if (!title) return;

  const episodeLine = formatEpisodeLine(state.episodeOrdinal, state.episodeName);
  const largeImage = pickDiscordImage(state.largeImage, ...(state.imageCandidates ?? []));
  const sig = `${title}|${episodeLine}|${largeImage}|${state.playing ? 1 : 0}`;
  const now = Date.now();
  const jumped = Math.abs(state.currentTime - lastPositionSec) > 5;

  if (!force && sig === lastSignature && !jumped && now - lastSentMs < 15_000) {
    return;
  }

  lastSignature = sig;
  lastSentMs = now;
  lastPositionSec = state.currentTime;

  const payload = {
    title,
    episode: episodeLine,
    largeImage,
    largeText: title,
    smallText: state.playing ? 'Mila' : 'Paused',
    playing: state.playing,
    currentTime: Math.max(0, state.currentTime || 0),
    duration: Math.max(0, state.duration || 0),
    buttons: [
      { label: 'Watch in Mila', url: buildWatchUrl(state) },
      { label: 'Download Mila', url: DOWNLOAD_URL }
    ]
  };

  void bridge.SetDiscordPresence(JSON.stringify(payload)).catch(() => {});
}

export function clearDiscordPresence(): void {
  lastSignature = '';
  lastSentMs = 0;
  lastPositionSec = 0;
  const bridge = getWailsMilaBridge();
  if (typeof bridge?.ClearDiscordPresence !== 'function') return;
  void bridge.ClearDiscordPresence().catch(() => {});
}
