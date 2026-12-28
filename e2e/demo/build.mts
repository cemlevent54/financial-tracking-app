/** Sahne karelerini docs/media çıktılarına çevirir (ffmpeg) ve sınırları denetler. */
import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { chromium, type Browser } from "@playwright/test";
import { CAPTURE_SCALE, CARDS, DESKTOP, OUTPUT, TIMING } from "./constants.ts";
import type { SceneMeta } from "./recorder.ts";

const WORK = join(import.meta.dirname, ".work");
const BUILD = join(WORK, "build");
// Kayıtlı yanıtla yapılan taslak kayıtlar repoya yazılmaz.
const MEDIA = process.env.DEMO_REPLAY_DIR ? join(WORK, "draft") : resolve(import.meta.dirname, "../../docs/media");
const { fps } = OUTPUT;
const X264 = ["-an", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-r", String(fps)];

const ffmpeg = (...args: string[]) => execFileSync("ffmpeg", ["-y", "-loglevel", "error", ...args], { stdio: "inherit" });
const load = (name: string): SceneMeta => JSON.parse(readFileSync(join(WORK, name, "meta.json"), "utf8"));

/** Kesilen aralıklar çıkarıldıktan sonraki zaman (ms). */
const outTime = (meta: SceneMeta, t: number) =>
  t - meta.cuts.reduce((sum, [a, b]) => sum + Math.max(0, Math.min(t, b) - a), 0);

const frameAt = (meta: SceneMeta, t: number) => {
  let file = meta.frames[0].file;
  for (const frame of meta.frames) {
    if (frame.t > t) break;
    file = frame.file;
  }
  return file;
};

/** Değişken aralıklı kareleri sabit kare hızlı bir diziye çevirir; dizin desenini döndürür. */
function sequence(name: string, meta: SceneMeta) {
  const dir = join(BUILD, `seq-${name}`);
  mkdirSync(dir, { recursive: true });
  let n = 0;
  for (let t = 0; t < meta.duration; t += 1000 / fps) {
    if (meta.cuts.some(([a, b]) => t >= a && t < b)) continue;
    symlinkSync(join(WORK, name, frameAt(meta, t)), join(dir, `${String(n++).padStart(5, "0")}.jpg`));
  }
  return join(dir, "%05d.jpg");
}

/** Yakınlaştırma anahtar karelerini zoompan ifadelerine çevirir (ease-in-out geçişli). */
function zoomFilter(meta: SceneMeta) {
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

async function render(browser: Browser, file: string, body: string, transparent: boolean) {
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

/** Bir sahneyi yakınlaştırma ve ekran yazılarıyla ara videoya çevirir. */
async function sceneSegment(browser: Browser, name: string) {
  const meta = load(name);
  const out = join(BUILD, `${name}.mp4`);
  const inputs: string[] = [];
  let graph = `[0:v]${zoomFilter(meta)},setsar=1[v0]`;
  for (const [i, caption] of meta.captions.entries()) {
    const png = await render(browser, join(BUILD, `${name}-${i}.png`), `<div class="caption">${caption.text}</div>`, true);
    const start = outTime(meta, caption.start) / 1000;
    const length = (outTime(meta, caption.end) - outTime(meta, caption.start)) / 1000;
    inputs.push("-loop", "1", "-framerate", String(fps), "-t", length.toFixed(2), "-i", png);
    graph +=
      `;[${i + 1}:v]format=rgba,fade=t=in:d=0.2:alpha=1,fade=t=out:st=${(length - 0.2).toFixed(2)}:d=0.2:alpha=1,` +
      `setpts=PTS+${start.toFixed(2)}/TB[c${i}];[v${i}][c${i}]overlay=eof_action=pass[v${i + 1}]`;
  }
  ffmpeg("-framerate", String(fps), "-i", sequence(name, meta), ...inputs, "-filter_complex", graph,
    "-map", `[v${meta.captions.length}]`, ...X264, "-crf", "12", out);
  return out;
}

function still(png: string, seconds: number, fade: boolean) {
  const out = png.replace(/\.png$/, ".mp4");
  const filter = fade ? `fade=t=in:d=0.25,fade=t=out:st=${seconds - 0.25}:d=0.25` : "null";
  ffmpeg("-loop", "1", "-framerate", String(fps), "-t", String(seconds), "-i", png, "-vf", filter, ...X264, "-crf", "12", out);
  return out;
}

const card = (browser: Browser, name: string, body: string) =>
  render(browser, join(BUILD, `${name}.png`), `<div class="card">${body}</div>`, false);

async function video(browser: Browser) {
  // Kanca: kahraman anın dolu formu; README kapağı da aynı kare.
  const hero = load("hero");
  const frame = join(WORK, "hero", frameAt(hero, hero.marks.filled));
  const title = await render(browser, join(BUILD, "title.png"),
    `<div class="caption" style="font-size:30px">${CARDS.hookTitle}<small>“dün migros 450 tl kartla”</small></div>`, true);
  const poster = join(MEDIA, "poster.png");
  ffmpeg("-i", frame, "-i", title, "-filter_complex",
    `[0:v]scale=${DESKTOP.width}:${DESKTOP.height}:flags=lanczos[b];[b][1:v]overlay`, "-frames:v", "1", "-update", "1", poster);
  const hook = join(BUILD, "hook.png");
  copyFileSync(poster, hook);

  const segments = [
    still(hook, CARDS.hookSeconds, false),
    still(await card(browser, "problem", `<h1>${CARDS.problem}</h1>`), CARDS.problemSeconds, true),
    await sceneSegment(browser, "hero"),
    await sceneSegment(browser, "unsure"),
    await sceneSegment(browser, "panel"),
    await sceneSegment(browser, "portfolio"),
    still(await card(browser, "outro",
      `<h1>${CARDS.product}</h1><code>${CARDS.command}</code><p>${CARDS.repo}</p>`), CARDS.outroSeconds, false),
  ];
  const list = join(BUILD, "segments.txt");
  writeFileSync(list, segments.map((s) => `file '${s}'`).join("\n"));
  const out = join(MEDIA, "demo.mp4");
  ffmpeg("-f", "concat", "-safe", "0", "-i", list, ...X264, "-crf", String(OUTPUT.crf), "-movflags", "+faststart", out);
  return out;
}

function gif(name: string, file: string, width: number) {
  const meta = load(name);
  const out = join(MEDIA, file);
  ffmpeg("-framerate", String(fps), "-i", sequence(name, meta), "-filter_complex",
    `fps=${OUTPUT.gifFps},scale=${width}:-1:flags=lanczos,split[a][b];[a]palettegen=stats_mode=diff[p];` +
    `[b][p]paletteuse=dither=none:diff_mode=rectangle`, "-loop", "0", out);
  return out;
}

const probe = (file: string) =>
  JSON.parse(execFileSync("ffprobe", ["-v", "error", "-of", "json", "-show_streams", "-show_format", file]).toString());

rmSync(BUILD, { recursive: true, force: true });
mkdirSync(BUILD, { recursive: true });
mkdirSync(MEDIA, { recursive: true });
const browser = await chromium.launch({ executablePath: process.env.PLAYWRIGHT_CHROMIUM_PATH || undefined });
const mp4 = await video(browser);
await browser.close();
const gifs = [gif("gif-quick-add", "quick-add.gif", load("gif-quick-add").size.width),
  gif("gif-dashboard", "dashboard.gif", OUTPUT.dashboardGifWidth)];

const errors: string[] = [];
let total = 0;
for (const file of [mp4, ...gifs, join(MEDIA, "poster.png")]) {
  const size = statSync(file).size;
  total += size;
  const { streams, format } = probe(file);
  const seconds = Number(format.duration ?? 0);
  console.log(`${file}: ${(size / 1e6).toFixed(2)} MB, ${streams[0].codec_name} ${streams[0].width}x${streams[0].height}` +
    (file.endsWith(".png") ? "" : `, ${seconds.toFixed(1)} sn`));
  if (file.endsWith(".mp4")) {
    if (size >= OUTPUT.limits.video) errors.push("demo.mp4 boyut sınırını aşıyor");
    if (streams.length !== 1 || streams[0].codec_name !== "h264" || streams[0].pix_fmt !== "yuv420p") {
      errors.push("demo.mp4 tek H.264 yuv420p akışı olmalı (ses yok)");
    }
    if (seconds < OUTPUT.seconds.min || seconds > OUTPUT.seconds.max) errors.push(`video süresi ${seconds.toFixed(1)} sn`);
  }
  if (file.endsWith(".gif") && size >= OUTPUT.limits.gif) errors.push(`${file} boyut sınırını aşıyor`);
}
console.log(`toplam ${(total / 1e6).toFixed(2)} MB`);
if (total >= OUTPUT.limits.total) errors.push("toplam boyut sınırı aşıldı");
if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
