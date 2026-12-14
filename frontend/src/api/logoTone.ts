/**
 * Inspects a same-origin loaded PNG title logo and returns true if nearly all
 * visible opaque pixels are dark ink (so CSS can cleanly invert it for dark backdrops).
 */
export function isDarkTitleLogo(img: HTMLImageElement): boolean {
  try {
    const w = Math.min(48, img.naturalWidth || 0);
    const h = Math.min(48, img.naturalHeight || 0);
    if (w <= 0 || h <= 0) return false;

    const canvas = document.createElement('canvas');
    canvas.width = w;
    canvas.height = h;
    const ctx = canvas.getContext('2d', { willReadFrequently: true });
    if (!ctx) return false;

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

    if (opaqueCount < 8) return false;
    return lumaSum / opaqueCount < 62;
  } catch {
    return false;
  }
}
