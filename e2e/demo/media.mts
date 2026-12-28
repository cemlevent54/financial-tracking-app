/** Demo ve tur montajının ortak ffmpeg yardımcıları. */
import { execFileSync } from "node:child_process";
import { mkdirSync, readFileSync, symlinkSync } from "node:fs";
import { join } from "node:path";
import type { Browser } from "@playwright/test";
import { CAPTURE_SCALE, DESKTOP, OUTPUT, TIMING } from "./constants.ts";
import type { SceneMeta } from "./recorder.ts";

export const WORK = join(import.meta.dirname, ".work");
const { fps } = OUTPUT;
export const X264 = ["-an", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-r", String(fps)];

export const ffmpeg = (...args: string[]) => execFileSync("ffmpeg", ["-y", "-loglevel", "error", ...args], { stdio: "inherit" });
export const load = (name: string): SceneMeta => JSON.parse(readFileSync(join(WORK, name, "meta.json"), "utf8"));

/** Kesilen aralıklar çıkarıldıktan sonraki zaman (ms). */
export const outTime = (meta: SceneMeta, t: number) =>
  t - meta.cuts.reduce((sum, [a, b]) => sum + Math.max(0, Math.min(t, b) - a), 0);

export const frameAt = (meta: SceneMeta, t: number) => {
  let file = meta.frames[0].file;
  for (const frame of meta.frames) {
    if (frame.t > t) break;
    file = frame.file;
  }
  return file;
};

/** Değişken aralıklı kareleri sabit kare hızlı bir diziye çevirir; dizin desenini döndürür. */
export function sequence(build: string, name: string, meta: SceneMeta) {
  const dir = join(build, `seq-${name}`);
  mkdirSync(dir, { recursive: true });
  let n = 0;
  for (let t = 0; t < meta.duration; t += 1000 / fps) {
    if (meta.cuts.some(([a, b]) => t >= a && t < b)) continue;
    symlinkSync(join(WORK, name, frameAt(meta, t)), join(dir, `${String(n++).padStart(5, "0")}.jpg`));
  }
  return join(dir, "%05d.jpg");
}

/** Yakınlaştırma anahtar karelerini zoompan ifadelerine çevirir (ease-in-out geçişli). */
export function zoomFilter(meta: SceneMeta) {
  const { width, height } = meta.size;
  const size = `${width}x${height}`;
  if (!meta.zooms.length) return `scale=${width}:${height}:flags=lanczos`;
  const frames = Math.round((TIMING.zoom / 1000) * fps);
  const curve = (key: "scale" | "x" | "y", initial: number) => {
    let previous = initial;
    let expression = `${initial}`;
    for (const zoom of meta.zooms) {
      const p = `clip((on-${Math.round((outTime(meta, zoom.t) / 1000) * fps)})/${frames},0,1)`;
      expression += `+(${(zoom[key] - previous).toFixed(3)})*${p}*${p}*(3-2*${p})`;
      previous = zoom[key];
    }
    return expression;
  };
  const x = `(${curve("x", width / 2)})*${CAPTURE_SCALE}-iw/zoom/2`;
  const y = `(${curve("y", height / 2)})*${CAPTURE_SCALE}-ih/zoom/2`;
  return `zoompan=z='${curve("scale", 1)}':x='${x}':y='${y}':d=1:s=${size}:fps=${fps}`;
}

export async function render(browser: Browser, file: string, body: string, transparent: boolean) {
  const page = await browser.newPage({ viewport: DESKTOP });
  await page.setContent(`<style>
    html,body{margin:0;height:100%;font-family:system-ui,"Segoe UI",Roboto,sans-serif;color:#fff}
    body{background:${transparent ? "transparent" : "#080c17"}}
    .caption{position:fixed;left:20px;bottom:24px;padding:12px 18px;border-radius:12px;background:rgba(3,6,14,.88);
      border:1px solid rgba(45,212,191,.55);font-size:24px;font-weight:600;white-space:nowrap}
    .caption small{display:block;margin-top:4px;font-size:18px;font-weight:400;color:#99f6e4}
    .card{height:100%;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:28px;text-align:center}
    h1{margin:0;font-size:52px}
    code{font:600 34px ui-monospace,Menlo,Consolas,monospace;padding:14px 28px;border-radius:12px;background:#111a2e;color:#2dd4bf}
    p{margin:0;font-size:24px;color:#cbd5e1}
  </style>${body}`);
  await page.screenshot({ path: file, omitBackground: transparent });
  await page.close();
  return file;
}

export function still(png: string, seconds: number, fade: boolean) {
  const out = png.replace(/\.png$/, ".mp4");
  const filter = fade ? `fade=t=in:d=0.25,fade=t=out:st=${seconds - 0.25}:d=0.25` : "null";
  ffmpeg("-loop", "1", "-framerate", String(fps), "-t", String(seconds), "-i", png, "-vf", filter, ...X264, "-crf", "12", out);
  return out;
}

export const probe = (file: string) =>
  JSON.parse(execFileSync("ffprobe", ["-v", "error", "-of", "json", "-show_streams", "-show_format", file]).toString());
