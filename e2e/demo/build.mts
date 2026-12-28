/** Sahne karelerini docs/media çıktılarına çevirir (ffmpeg) ve sınırları denetler. */
import { copyFileSync, mkdirSync, rmSync, statSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { chromium, type Browser } from "@playwright/test";
import { CARDS, DESKTOP, OUTPUT } from "./constants.ts";
import { ffmpeg, frameAt, load, outTime, probe, render, sequence, still, WORK, X264, zoomFilter } from "./media.mts";

const BUILD = join(WORK, "build");
// Kayıtlı yanıtla yapılan taslak kayıtlar repoya yazılmaz.
const MEDIA = process.env.DEMO_REPLAY_DIR ? join(WORK, "draft") : resolve(import.meta.dirname, "../../docs/media");
const { fps } = OUTPUT;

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
  ffmpeg("-framerate", String(fps), "-i", sequence(BUILD, name, meta), ...inputs, "-filter_complex", graph,
    "-map", `[v${meta.captions.length}]`, ...X264, "-crf", "12", out);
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
  ffmpeg("-framerate", String(fps), "-i", sequence(BUILD, name, meta), "-filter_complex",
    `fps=${OUTPUT.gifFps},scale=${width}:-1:flags=lanczos,split[a][b];[a]palettegen=stats_mode=diff[p];` +
    `[b][p]paletteuse=dither=none:diff_mode=rectangle`, "-loop", "0", out);
  return out;
}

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
