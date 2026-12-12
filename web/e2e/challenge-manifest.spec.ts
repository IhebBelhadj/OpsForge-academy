import { expect, type Page, test } from "@playwright/test";

// A manifest challenge judged through the platform on the fake OpsForge, whose judge refuses a file holding FAIL
// (kubectl's apply exits 1) and passes every other: Run dry-runs, Submit applies and tests.

/** One line of flow YAML: Monaco re-indents a pasted block's lines, which would break block YAML. */
const pod = (image: string) =>
  `{apiVersion: v1, kind: Pod, metadata: {name: web}, spec: {containers: [{name: web, image: ${image}}]}}`;

/** Replaces the file in Monaco. */
async function write(page: Page, text: string) {
  const code = page.locator(".monaco-editor .view-lines").first();
  await code.click();
  await page.keyboard.press("ControlOrMeta+A");
  await page.keyboard.press("Delete");
  await page.keyboard.insertText(text);
  await expect(code).toContainText(text.slice(-20));
}

test("a manifest challenge: run, an invalid submission, then accepted and the solution", async ({ page }) => {
  await page.goto("/learn/k8s-intro/first-pod");
  await expect(page.getByRole("heading", { level: 1, name: "First pod" })).toBeVisible();
  await expect(page.locator(".monaco-editor .view-lines").first()).toContainText("kind: Pod", { timeout: 15_000 });

  await page.getByRole("button", { name: "Run" }).click();
  await expect(page.getByText("Valid manifest")).toBeVisible();

  await write(page, pod("traefik/whoami-FAIL"));
  await page.getByRole("button", { name: "Submit" }).click();
  await expect(page.getByText("Invalid manifest", { exact: true })).toBeVisible();
  await expect(page.getByText("error: FAIL in manifest")).toBeVisible();

  await write(page, pod("traefik/whoami"));
  await page.getByRole("button", { name: "Submit" }).click();
  await expect(page.getByText("Accepted", { exact: true })).toBeVisible();

  await page.getByRole("tab", { name: "Solution" }).click();
  await expect(page.getByRole("tabpanel", { name: "Solution" })).toContainText("image: traefik/whoami");
});
