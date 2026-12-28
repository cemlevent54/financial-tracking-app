/** Demo kaydının tüm süre, boyut ve metin sabitleri (süreler ms). */
export const DESKTOP = { width: 1280, height: 800 };
export const MOBILE = { width: 390, height: 844 };
/** Kareler 2x alınır: yakınlaştırınca metin keskin kalır. */
export const CAPTURE_SCALE = 2;

export const TIMEZONE = "Europe/Istanbul";

export const SENTENCE = "dün migros 450 tl kartla";
export const VAGUE_SENTENCE = "bir şeyler aldım";

export const TIMING = {
  typeDelay: 75,
  move: 550,
  beforeClick: 320,
  afterAction: 600,
  read: 1800,
  /** Model yanıtı bundan uzun sürerse fazlası videodan kesilir. */
  maxModelWait: 3000,
  scroll: 700,
  zoom: 400,
  /** Sayaç animasyonu bu süre boyunca değişmezse bitmiş sayılır. */
  settled: 600,
};

export const ZOOM = 1.3;

export const CARDS = {
  hookSeconds: 3,
  problemSeconds: 2.2,
  outroSeconds: 5,
  hookTitle: "One sentence. Form filled.",
  problem: "Logging an expense took six fields.",
  product: "Financial Tracking App",
  command: "docker compose up",
  repo: "github.com/cemlevent54/financial-tracking-app",
};

export const OUTPUT = {
  fps: 30,
  crf: 23,
  gifFps: 12,
  dashboardGifWidth: 960,
  limits: { video: 10e6, gif: 4e6, total: 15e6 },
  seconds: { min: 60, max: 90 },
};
