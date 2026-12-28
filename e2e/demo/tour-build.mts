/** Uygulama turu sahnelerini docs/media/tour-tr.mp4 ve kapağına çevirir. */
import { mkdirSync, rmSync, statSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { chromium, type Browser } from "@playwright/test";
import { DESKTOP, OUTPUT } from "./constants.ts";
import { ffmpeg, frameAt, load, outTime, probe, render, sequence, still, WORK, X264, zoomFilter } from "./media.mts";
import { TOUR_CARDS, TOUR_SECONDS, TOUR_SIZE } from "./tour-constants.ts";

const BUILD = join(WORK, "tour-build");
const MEDIA = process.env.DEMO_REPLAY_DIR ? join(WORK, "draft") : resolve(import.meta.dirname, "../../docs/media");
const SCENES = ["login", "panel", "list", "calendar", "cash", "portfolio", "debts", "expenses", "monthly", "settings",
  "topbar"].map((s) => `tour-${s}`);
const { fps } = OUTPUT;
const BAR = DESKTOP.height - TOUR_SIZE.height;

const bar = (body: string) => `<style>
  .bar{position:fixed;left:0;right:0;bottom:0;height:${BAR}px;display:flex;align-items:center;gap:14px;padding:0 22px;
    font-size:25px;font-weight:600;white-space:nowrap}
  .bar::before{content:"";width:5px;height:30px;border-radius:3px;background:#2dd4bf}
</style><div class="bar" lang="tr">${body}</div>`;

/** Sahneyi altına açıklama şeridi ekleyerek ara videoya çevirir. */
async function segment(browser: Browser, name: string) {
  const meta = load(name);
  const out = join(BUILD, `${name}.mp4`);
  const end = outTime(meta, meta.duration) / 1000;
  const starts = meta.captions.map((c) => outTime(meta, c.start) / 1000);
  const inputs: string[] = [];
  let graph = `[0:v]${zoomFilter(meta)},pad=${DESKTOP.width}:${DESKTOP.height}:0:0:color=0x03060e,setsar=1[v0]`;
  for (const [i, caption] of meta.captions.entries()) {
    const png = await render(browser, join(BUILD, `${name}-${i}.png`), bar(caption.text), true);
    const length = (starts[i + 1] ?? end) - starts[i];
    inputs.push("-loop", "1", "-framerate", String(fps), "-t", length.toFixed(2), "-i", png);
    graph +=
      `;[${i + 1}:v]format=rgba,fade=t=in:d=0.2:alpha=1,setpts=PTS+${starts[i].toFixed(2)}/TB[c${i}];` +
      `[v${i}][c${i}]overlay=eof_action=pass[v${i + 1}]`;
  }
  ffmpeg("-framerate", String(fps), "-i", sequence(BUILD, name, meta), ...inputs, "-filter_complex", graph,
    "-map", `[v${meta.captions.length}]`, ...X264, "-crf", "12", out);
  console.log(`${name}: ${end.toFixed(1)} sn`);
  return { out, seconds: end };
}

const card = (browser: Browser, name: string, body: string) =>
  render(browser, join(BUILD, `${name}.png`), `<div class="card" lang="tr">${body}</div>`, false);

rmSync(BUILD, { recursive: true, force: true });
mkdirSync(BUILD, { recursive: true });
mkdirSync(MEDIA, { recursive: true });
const browser = await chromium.launch({ executablePath: process.env.PLAYWRIGHT_CHROMIUM_PATH || undefined });

const intro = still(await card(browser, "intro", `<h1>${TOUR_CARDS.product}</h1><p>${TOUR_CARDS.intro}</p>`),
  TOUR_CARDS.introSeconds, true);
const segments = [intro];
let at: number = TOUR_CARDS.introSeconds;
for (const name of SCENES) {
  const { out, seconds } = await segment(browser, name);
  console.log(`  başlangıç ${Math.floor(at / 60)}:${String(Math.floor(at % 60)).padStart(2, "0")}`);
  at += seconds;
  segments.push(out);
}
segments.push(still(await card(browser, "outro",
  `<h1>${TOUR_CARDS.product}</h1><p>${TOUR_CARDS.outro}</p><p style="color:#2dd4bf;font-weight:600">${TOUR_CARDS.tryIt}</p>`),
  TOUR_CARDS.outroSeconds, false));

// Kapak: Panel sahnesinin ilk karesi ve başlık şeridi.
const panel = load("tour-panel");
const title = await render(browser, join(BUILD, "title.png"), bar(`${TOUR_CARDS.product} · ${TOUR_CARDS.posterTitle}`), true);
const poster = join(MEDIA, "tour-tr-poster.png");
ffmpeg("-i", join(WORK, "tour-panel", frameAt(panel, 500)), "-i", title, "-filter_complex",
  `[0:v]scale=${TOUR_SIZE.width}:${TOUR_SIZE.height}:flags=lanczos,pad=${DESKTOP.width}:${DESKTOP.height}:0:0:color=0x03060e[b];` +
  `[b][1:v]overlay`, "-frames:v", "1", "-update", "1", poster);
await browser.close();

const list = join(BUILD, "segments.txt");
writeFileSync(list, segments.map((s) => `file '${s}'`).join("\n"));
const out = join(MEDIA, "tour-tr.mp4");
ffmpeg("-f", "concat", "-safe", "0", "-i", list, ...X264, "-crf", String(OUTPUT.crf), "-movflags", "+faststart", out);

const { streams, format } = probe(out);
const seconds = Number(format.duration);
const size = statSync(out).size;
console.log(`${out}: ${(size / 1e6).toFixed(2)} MB, ${streams[0].codec_name} ${streams[0].width}x${streams[0].height}, ` +
  `${seconds.toFixed(1)} sn`);
const errors: string[] = [];
if (size >= OUTPUT.limits.video) errors.push("tour-tr.mp4 boyut sınırını aşıyor");
if (streams.length !== 1 || streams[0].codec_name !== "h264" || streams[0].pix_fmt !== "yuv420p") {
  errors.push("tour-tr.mp4 tek H.264 yuv420p akışı olmalı (ses yok)");
}
if (seconds < TOUR_SECONDS.min || seconds > TOUR_SECONDS.max) errors.push(`video süresi ${seconds.toFixed(1)} sn`);
const total = ["demo.mp4", "quick-add.gif", "dashboard.gif", "poster.png"]
  .map((f) => statSync(resolve(import.meta.dirname, "../../docs/media", f)).size)
  .reduce((sum, n) => sum + n, size + statSync(poster).size);
console.log(`docs/media toplamı ${(total / 1e6).toFixed(2)} MB`);
if (total >= OUTPUT.limits.total) errors.push("toplam boyut sınırı aşıldı");
if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
