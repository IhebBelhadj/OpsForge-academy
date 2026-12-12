import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { defineConfig, devices } from "@playwright/test";

// The e2e suite drives the real binary (make academy builds it with this web app embedded) against the fake
// OpsForge API (academy/bin/opsforge-fake: an empty lab, every step valid), a throwaway data folder and its own
// database, academy_e2e on the test server (`make e2e` drops it first; academy serve creates it).
const port = 18090;
const opsforgePort = 18092;
const data = mkdtempSync(join(tmpdir(), "academy-e2e-"));
const database = new URL(
  process.env.ACADEMY_TEST_DATABASE_URL ?? "postgres://academy:academy@127.0.0.1:55433/academy?sslmode=disable",
);
database.pathname = "/academy_e2e";

export default defineConfig({
  testDir: "e2e",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [["github"], ["html", { open: "never" }]] : "list",
  use: { baseURL: `http://127.0.0.1:${String(port)}`, trace: "retain-on-failure" },
  // The projects share the one learner, who runs one lab at a time: they run one after another (the tests of each
  // in parallel), so a project's lab journey never meets another's lab
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    {
      name: "chromium-390",
      use: { ...devices["Desktop Chrome"], viewport: { width: 390, height: 844 } },
      dependencies: ["chromium"],
    },
    ...(process.env.CI
      ? [{ name: "firefox", use: { ...devices["Desktop Firefox"] }, dependencies: ["chromium-390"] }]
      : []),
  ],
  webServer: [
    {
      command: `../academy/bin/opsforge-fake -addr 127.0.0.1:${String(opsforgePort)} -token-file ${join(data, "opsforge-token")}`,
      url: `http://127.0.0.1:${String(opsforgePort)}/v1/version`,
      reuseExistingServer: false,
      timeout: 20_000,
    },
    {
      command: `../academy/bin/academy serve --addr 127.0.0.1:${String(port)} --data ${data} --content ../academy/testdata/packs --opsforge-url http://127.0.0.1:${String(opsforgePort)} --database '${database.toString()}' --log-level warn`,
      url: `http://127.0.0.1:${String(port)}/healthz`,
      reuseExistingServer: false,
      timeout: 20_000,
    },
  ],
});
