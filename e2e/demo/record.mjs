// `npm run record`: sahneleri kaydeder, sonra montajlar. Argümanlar Playwright'a geçer (ör. -g scene_hero).
import { spawnSync } from "node:child_process";

const run = (args) => {
  const { status } = spawnSync(process.execPath, args, { stdio: "inherit" });
  if (status !== 0) process.exit(status ?? 1);
};
// `--tour`: Türkçe uygulama turu (`npm run record:tour`).
const tour = process.argv[2] === "--tour";
const args = process.argv.slice(tour ? 3 : 2);
run(["node_modules/@playwright/test/cli.js", "test", "-c", tour ? "tour.config.ts" : "demo.config.ts", ...args]);
run(["--no-warnings", "--experimental-strip-types", tour ? "demo/tour-build.mts" : "demo/build.mts"]);
