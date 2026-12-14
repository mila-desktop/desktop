import {
  RESTORE_PASS_1,
  RESTORE_PASS_2,
  RESTORE_PASS_3,
  RESTORE_PASS_4,
  UPSCALE_PASS_1,
  UPSCALE_PASS_2,
  UPSCALE_PASS_3,
  UPSCALE_PASS_4,
  UPSCALE_PASS_5,
  VERTEX_SHADER_300
} from './shaders';

export interface WebGLUpscalerOptions {
  maxWidth?: number;
  maxHeight?: number;
  onError?: (reason: string) => void;
}

interface PassProgram {
  program: WebGLProgram;
  uTex0: WebGLUniformLocation | null;
  uTex1: WebGLUniformLocation | null;
  uSrcSize: WebGLUniformLocation | null;
  uSrcPt: WebGLUniformLocation | null;
}

interface FboTarget {
  fbo: WebGLFramebuffer;
  tex: WebGLTexture;
  width: number;
  height: number;
}

const DEFAULT_MAX_W = 2560;
const DEFAULT_MAX_H = 1440;

export function isWebGLUpscalerSupported(): boolean {
  if (typeof document === 'undefined') return false;
  try {
    const probe = document.createElement('canvas');
    const gl = probe.getContext('webgl2', {
      alpha: false,
      antialias: false,
      depth: false,
      stencil: false,
      powerPreference: 'high-performance'
    });
    if (!gl) return false;
    const ok = Boolean(
      gl.getExtension('EXT_color_buffer_float') || gl.getExtension('EXT_color_buffer_half_float')
    );
    gl.getExtension('WEBGL_lose_context')?.loseContext();
    return ok;
  } catch {
    return false;
  }
}

function compileShader(gl: WebGL2RenderingContext, type: number, source: string): WebGLShader {
  const shader = gl.createShader(type);
  if (!shader) throw new Error('Failed to allocate WebGL2 shader');
  gl.shaderSource(shader, source);
  gl.compileShader(shader);
  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    const log = gl.getShaderInfoLog(shader) || 'Unknown shader compile error';
    gl.deleteShader(shader);
    throw new Error(log);
  }
  return shader;
}

function linkPass(gl: WebGL2RenderingContext, vs: WebGLShader, fsSource: string): PassProgram {
  const fs = compileShader(gl, gl.FRAGMENT_SHADER, fsSource);
  const program = gl.createProgram();
  if (!program) {
    gl.deleteShader(fs);
    throw new Error('Failed to create WebGL2 program');
  }
  gl.attachShader(program, vs);
  gl.attachShader(program, fs);
  gl.linkProgram(program);
  gl.deleteShader(fs);

  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    const log = gl.getProgramInfoLog(program) || 'Unknown program link error';
    gl.deleteProgram(program);
    throw new Error(log);
  }

  return {
    program,
    uTex0: gl.getUniformLocation(program, 'uTex0'),
    uTex1: gl.getUniformLocation(program, 'uTex1'),
    uSrcSize: gl.getUniformLocation(program, 'uSrcSize'),
    uSrcPt: gl.getUniformLocation(program, 'uSrcPt')
  };
}

function createTexture(
  gl: WebGL2RenderingContext,
  filter: number
): WebGLTexture {
  const tex = gl.createTexture();
  if (!tex) throw new Error('Failed to create WebGL2 texture');
  gl.bindTexture(gl.TEXTURE_2D, tex);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, filter);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, filter);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
  return tex;
}

function createFbo(
  gl: WebGL2RenderingContext,
  width: number,
  height: number,
  isFloat: boolean,
  linearFloat: boolean
): FboTarget {
  const filter = isFloat ? (linearFloat ? gl.LINEAR : gl.NEAREST) : gl.LINEAR;
  const tex = createTexture(gl, filter);
  if (isFloat) {
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA16F, width, height, 0, gl.RGBA, gl.HALF_FLOAT, null);
  } else {
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, width, height, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
  }

  const fbo = gl.createFramebuffer();
  if (!fbo) {
    gl.deleteTexture(tex);
    throw new Error('Failed to create WebGL2 framebuffer');
  }
  gl.bindFramebuffer(gl.FRAMEBUFFER, fbo);
  gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, tex, 0);
  gl.bindFramebuffer(gl.FRAMEBUFFER, null);

  return { fbo, tex, width, height };
}

function destroyFbo(gl: WebGL2RenderingContext, target: FboTarget | null): void {
  if (!target) return;
  gl.deleteFramebuffer(target.fbo);
  gl.deleteTexture(target.tex);
}

type RvfcVideo = HTMLVideoElement & {
  requestVideoFrameCallback?: (cb: () => void) => number;
  cancelVideoFrameCallback?: (id: number) => void;
};

export class WebGLUpscaler {
  private video: RvfcVideo;
  private canvas: HTMLCanvasElement;
  private gl: WebGL2RenderingContext | null = null;
  private vao: WebGLVertexArrayObject | null = null;
  private videoTex: WebGLTexture | null = null;
  private linearFloat = false;

  private restorePasses: PassProgram[] = [];
  private upscalePasses: PassProgram[] = [];

  private pingFbo: FboTarget | null = null;
  private pongFbo: FboTarget | null = null;
  private restoredFbo: FboTarget | null = null;

  private running = false;
  private disposed = false;
  private rafId = 0;
  private rvfcId = 0;
  private lastVideoTime = -1;
  private lastSrcW = 0;
  private lastSrcH = 0;
  private resizeObserver: ResizeObserver | null = null;

  private maxWidth: number;
  private maxHeight: number;
  private onError?: (reason: string) => void;

  constructor(video: HTMLVideoElement, canvas: HTMLCanvasElement, opts: WebGLUpscalerOptions = {}) {
    this.video = video as RvfcVideo;
    this.canvas = canvas;
    this.maxWidth = opts.maxWidth ?? DEFAULT_MAX_W;
    this.maxHeight = opts.maxHeight ?? DEFAULT_MAX_H;
    this.onError = opts.onError;
  }

  private initGl(): boolean {
    if (this.gl) return true;
    const gl = this.canvas.getContext('webgl2', {
      alpha: false,
      antialias: false,
      depth: false,
      stencil: false,
      preserveDrawingBuffer: false,
      desynchronized: true,
      powerPreference: 'high-performance'
    });
    if (!gl) {
      this.onError?.('WebGL2 is not available');
      return false;
    }

    const hasFloatFbo = Boolean(
      gl.getExtension('EXT_color_buffer_float') || gl.getExtension('EXT_color_buffer_half_float')
    );
    if (!hasFloatFbo) {
      this.onError?.('Float render targets unavailable');
      return false;
    }
    this.linearFloat = Boolean(gl.getExtension('OES_texture_half_float_linear'));

    try {
      const vs = compileShader(gl, gl.VERTEX_SHADER, VERTEX_SHADER_300);
      this.restorePasses = [
        linkPass(gl, vs, RESTORE_PASS_1),
        linkPass(gl, vs, RESTORE_PASS_2),
        linkPass(gl, vs, RESTORE_PASS_3),
        linkPass(gl, vs, RESTORE_PASS_4)
      ];
      this.upscalePasses = [
        linkPass(gl, vs, UPSCALE_PASS_1),
        linkPass(gl, vs, UPSCALE_PASS_2),
        linkPass(gl, vs, UPSCALE_PASS_3),
        linkPass(gl, vs, UPSCALE_PASS_4),
        linkPass(gl, vs, UPSCALE_PASS_5)
      ];
      gl.deleteShader(vs);

      this.vao = gl.createVertexArray();
      this.videoTex = createTexture(gl, gl.LINEAR);
      gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, true);
      this.gl = gl;
      return true;
    } catch (err) {
      this.onError?.(err instanceof Error ? err.message : 'Failed to initialize Anime4K shaders');
      this.cleanupGl();
      return false;
    }
  }

  private ensureFbos(gl: WebGL2RenderingContext, srcW: number, srcH: number): void {
    if (this.pingFbo && this.pingFbo.width === srcW && this.pingFbo.height === srcH) return;
    destroyFbo(gl, this.pingFbo);
    destroyFbo(gl, this.pongFbo);
    destroyFbo(gl, this.restoredFbo);
    this.pingFbo = createFbo(gl, srcW, srcH, true, this.linearFloat);
    this.pongFbo = createFbo(gl, srcW, srcH, true, this.linearFloat);
    this.restoredFbo = createFbo(gl, srcW, srcH, false, false);
  }

  private syncCanvasSize(srcW: number, srcH: number): void {
    const rect = this.canvas.getBoundingClientRect();
    const dpr = Math.min(window.devicePixelRatio || 1, 1.5);
    const desiredW = Math.min(this.maxWidth, Math.max(2, Math.round(rect.width * dpr)));
    const desiredH = Math.min(this.maxHeight, Math.max(2, Math.round(rect.height * dpr)));

    const videoAspect = srcW / srcH;
    let outW = desiredW;
    let outH = Math.round(outW / videoAspect);
    if (outH > desiredH) {
      outH = desiredH;
      outW = Math.round(outH * videoAspect);
    }

    outW = Math.max(2, outW);
    outH = Math.max(2, outH);

    if (this.canvas.width !== outW || this.canvas.height !== outH) {
      this.canvas.width = outW;
      this.canvas.height = outH;
    }
  }

  private runPass(
    gl: WebGL2RenderingContext,
    pass: PassProgram,
    targetFbo: WebGLFramebuffer | null,
    vpW: number,
    vpH: number,
    srcW: number,
    srcH: number,
    tex0: WebGLTexture,
    tex1: WebGLTexture | null = null
  ): void {
    gl.bindFramebuffer(gl.FRAMEBUFFER, targetFbo);
    gl.viewport(0, 0, vpW, vpH);
    gl.useProgram(pass.program);

    gl.activeTexture(gl.TEXTURE0);
    gl.bindTexture(gl.TEXTURE_2D, tex0);
    if (pass.uTex0) gl.uniform1i(pass.uTex0, 0);

    if (tex1 && pass.uTex1) {
      gl.activeTexture(gl.TEXTURE1);
      gl.bindTexture(gl.TEXTURE_2D, tex1);
      gl.uniform1i(pass.uTex1, 1);
    }

    if (pass.uSrcSize) gl.uniform2f(pass.uSrcSize, srcW, srcH);
    if (pass.uSrcPt) gl.uniform2f(pass.uSrcPt, 1 / srcW, 1 / srcH);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
  }

  public renderFrame(force = false): void {
    if (!this.running || this.disposed) return;
    const gl = this.gl;
    if (!gl || !this.videoTex || this.restorePasses.length < 4 || this.upscalePasses.length < 5) return;

    const video = this.video;
    if (video.readyState < 2 || video.videoWidth <= 0 || video.videoHeight <= 0) return;

    const srcW = video.videoWidth;
    const srcH = video.videoHeight;
    if (!force && video.currentTime === this.lastVideoTime && srcW === this.lastSrcW && srcH === this.lastSrcH) {
      return;
    }
    this.lastVideoTime = video.currentTime;
    this.lastSrcW = srcW;
    this.lastSrcH = srcH;

    this.ensureFbos(gl, srcW, srcH);
    this.syncCanvasSize(srcW, srcH);
    if (!this.pingFbo || !this.pongFbo || !this.restoredFbo) return;

    try {
      gl.activeTexture(gl.TEXTURE0);
      gl.bindTexture(gl.TEXTURE_2D, this.videoTex);
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, video);
    } catch (err) {
      this.stop();
      this.onError?.(err instanceof Error ? err.message : 'CORS blocked video texture read');
      return;
    }

    gl.bindVertexArray(this.vao);

    // Stage 1: Anime4K_Restore_CNN_S (4 passes)
    this.runPass(gl, this.restorePasses[0], this.pingFbo.fbo, srcW, srcH, srcW, srcH, this.videoTex);
    this.runPass(gl, this.restorePasses[1], this.pongFbo.fbo, srcW, srcH, srcW, srcH, this.pingFbo.tex);
    this.runPass(gl, this.restorePasses[2], this.pingFbo.fbo, srcW, srcH, srcW, srcH, this.pongFbo.tex);
    this.runPass(gl, this.restorePasses[3], this.restoredFbo.fbo, srcW, srcH, srcW, srcH, this.videoTex, this.pingFbo.tex);

    // Stage 2: Anime4K_Upscale_CNN_x2_S (5 passes -> screen)
    this.runPass(gl, this.upscalePasses[0], this.pingFbo.fbo, srcW, srcH, srcW, srcH, this.restoredFbo.tex);
    this.runPass(gl, this.upscalePasses[1], this.pongFbo.fbo, srcW, srcH, srcW, srcH, this.pingFbo.tex);
    this.runPass(gl, this.upscalePasses[2], this.pingFbo.fbo, srcW, srcH, srcW, srcH, this.pongFbo.tex);
    this.runPass(gl, this.upscalePasses[3], this.pongFbo.fbo, srcW, srcH, srcW, srcH, this.pingFbo.tex);
    this.runPass(
      gl,
      this.upscalePasses[4],
      null,
      this.canvas.width,
      this.canvas.height,
      srcW,
      srcH,
      this.restoredFbo.tex,
      this.pongFbo.tex
    );

    gl.bindVertexArray(null);
  }

  private scheduleNext(): void {
    if (!this.running || this.disposed) return;

    if (typeof this.video.requestVideoFrameCallback === 'function') {
      this.rvfcId = this.video.requestVideoFrameCallback(() => {
        this.rvfcId = 0;
        this.renderFrame(false);
        this.scheduleNext();
      });
    } else {
      this.rafId = window.requestAnimationFrame(() => {
        this.rafId = 0;
        this.renderFrame(false);
        this.scheduleNext();
      });
    }
  }

  public start(): boolean {
    if (this.disposed) return false;
    if (this.running) return true;
    if (!this.initGl()) return false;

    this.running = true;
    this.lastVideoTime = -1;

    if (typeof ResizeObserver !== 'undefined' && !this.resizeObserver) {
      this.resizeObserver = new ResizeObserver(() => {
        if (this.running) this.renderFrame(true);
      });
      this.resizeObserver.observe(this.canvas);
    }

    this.renderFrame(true);
    this.scheduleNext();
    return true;
  }

  public stop(): void {
    this.running = false;
    if (this.rafId) {
      window.cancelAnimationFrame(this.rafId);
      this.rafId = 0;
    }
    if (this.rvfcId && typeof this.video.cancelVideoFrameCallback === 'function') {
      this.video.cancelVideoFrameCallback(this.rvfcId);
      this.rvfcId = 0;
    }
    this.resizeObserver?.disconnect();
    this.resizeObserver = null;
  }

  private cleanupGl(): void {
    const gl = this.gl;
    if (!gl) return;
    destroyFbo(gl, this.pingFbo);
    destroyFbo(gl, this.pongFbo);
    destroyFbo(gl, this.restoredFbo);
    this.pingFbo = this.pongFbo = this.restoredFbo = null;
    if (this.videoTex) {
      gl.deleteTexture(this.videoTex);
      this.videoTex = null;
    }
    if (this.vao) {
      gl.deleteVertexArray(this.vao);
      this.vao = null;
    }
    for (const p of [...this.restorePasses, ...this.upscalePasses]) {
      gl.deleteProgram(p.program);
    }
    this.restorePasses = [];
    this.upscalePasses = [];
    this.gl = null;
  }

  public dispose(): void {
    this.stop();
    this.disposed = true;
    this.cleanupGl();
  }
}

export function createWebGLUpscaler(
  video: HTMLVideoElement,
  canvas: HTMLCanvasElement,
  opts?: WebGLUpscalerOptions
): WebGLUpscaler {
  return new WebGLUpscaler(video, canvas, opts);
}
