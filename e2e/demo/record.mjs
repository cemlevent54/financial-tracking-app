// `npm run record`: sahneleri kaydeder, sonra montajlar. Argümanlar Playwright'a geçer (ör. -g scene_hero).
import { spawnSync } from "node:child_process";

const run = (args) => {
  const { status } = spawnSync(process.execPath, args, { stdio: "inherit" });
  if (status !== 0) process.exit(status ?? 1);
};
run(["node_modules/@playwright/test/cli.js", "test", "-c", "demo.config.ts", ...process.argv.slice(2)]);
run(["--no-warnings", "--experimental-strip-types", "demo/build.mts"]);
