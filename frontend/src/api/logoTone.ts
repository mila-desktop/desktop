const darkLogoCache = new Map<string, boolean>();
let probeCanvas: HTMLCanvasElement | null = null;

/**
 * Inspects a same-origin loaded PNG title logo and returns true if nearly all
 * visible opaque pixels are dark ink (so CSS can cleanly invert it for dark backdrops).
 */
export function isDarkTitleLogo(img: HTMLImageElement): boolean {
  const key = img.currentSrc || img.src || '';
  if (key) {
    const cached = darkLogoCache.get(key);
    if (cached !== undefined) return cached;
  }

  try {
    const w = Math.min(32, img.naturalWidth || 0);
    const h = Math.min(32, img.naturalHeight || 0);
    if (w <= 0 || h <= 0) return false;

    if (!probeCanvas) {
      probeCanvas = document.createElement('canvas');
    }
    if (probeCanvas.width !== w) probeCanvas.width = w;
    if (probeCanvas.height !== h) probeCanvas.height = h;

    const ctx = probeCanvas.getContext('2d', { willReadFrequently: true });
    if (!ctx) return false;

    ctx.clearRect(0, 0, w, h);
    ctx.drawImage(img, 0, 0, w, h);
    const data = ctx.getImageData(0, 0, w, h).data;

    let opaqueCount = 0;
    let lumaSum = 0;
    for (let i = 0; i < data.length; i += 4) {
      const a = data[i + 3];
      if (a < 120) continue;
      opaqueCount++;
      lumaSum += 0.2126 * data[i] + 0.7152 * data[i + 1] + 0.0722 * data[i + 2];
    }

    const result = opaqueCount >= 8 && lumaSum / opaqueCount < 62;
    if (key) {
      darkLogoCache.set(key, result);
    }
    return result;
  } catch {
    return false;
  }
}
