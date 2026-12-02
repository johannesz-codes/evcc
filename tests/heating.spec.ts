import { test, expect } from "@playwright/test";
import { start, stop, restart, baseUrl } from "./evcc";
import { expectModalHidden, expectModalVisible } from "./utils";

const CONFIG = "heating.evcc.yaml";

test.use({ baseURL: baseUrl() });

test.beforeAll(async () => {
  await start(CONFIG);
});
test.afterAll(async () => {
  await stop();
});

test.beforeEach(async ({ page }) => {
  await page.goto("/");
});

test.describe("loadpoint", async () => {
  test("initial values", async ({ page }) => {
    const lp = page.getByTestId("loadpoint").first();
    await expect(lp.getByTestId("current-soc")).toContainText("40.0°C");
    await expect(lp.getByTestId("limit-soc")).toContainText("100.0°C");
  });

  test("change limit in 1° steps", async ({ page }) => {
    const lp = page.getByTestId("loadpoint").first();
    await lp.getByTestId("limit-soc").getByRole("combobox").selectOption("69.0°C");
    await expect(lp.getByTestId("limit-soc")).toContainText("69.0°C");
    await page.reload();
    await expect(lp.getByTestId("limit-soc")).toContainText("69.0°C");
  });
});

test.describe("energyflow", async () => {
  test("heating entry", async ({ page }) => {
    await page.getByTestId("energyflow").click();
    await expect(page.getByTestId("energyflow-entry-charging")).toHaveCount(0);

    const heating = page.getByTestId("energyflow-entry-heating");
    await expect(heating).toContainText("Heaters");
    await expect(heating).toContainText("1.3 kW");

    // heaters pick their own unit
    await heating.getByRole("button", { name: "Heaters" }).click();
    await expect(heating).toContainText("500 W");
    await expect(heating).toContainText("800 W");
  });
});

test.describe("integrated device", async () => {
  test("switch device modes without always charge option", async ({ page }) => {
    const lp = page.getByTestId("loadpoint").first();
    const mode = lp.getByTestId("mode");
    await expect(mode.getByRole("button", { name: "Off", exact: true })).toBeVisible();
    await expect(mode.getByRole("button", { name: "Smart", exact: true })).toBeVisible();
    await expect(mode.getByRole("button", { name: "On", exact: true })).toBeVisible();
    await expect(mode.getByRole("button", { name: "Always charge" })).toHaveCount(0);
  });

  test("continuous device modes with always charge option", async ({ page }) => {
    const lp = page.getByTestId("loadpoint").nth(1);
    const mode = lp.getByTestId("mode");
    await expect(mode.getByRole("button", { name: "Normal", exact: true })).toBeVisible();
    await expect(mode.getByRole("button", { name: "Smart", exact: true })).toBeVisible();
    await expect(mode.getByRole("button", { name: "Boost", exact: true })).toBeVisible();
    await mode.getByRole("button", { name: "Always charge" }).click();
    await expect(mode.getByRole("switch", { name: "Always heat" })).toBeVisible();
  });

  test("min temperature", async ({ page }) => {
    const lp = page.getByTestId("loadpoint").first();
    await lp.getByTestId("loadpoint-settings-button").last().click();
    const modal = page.getByTestId("loadpoint-settings-modal").first();
    await expectModalVisible(modal);
    const minTemp = modal.getByLabel("Min. temperature");
    await expect(minTemp).toHaveValue("0");
    await minTemp.selectOption("50.0°C");
    await modal.getByRole("button", { name: "Close" }).click();
    await expectModalHidden(modal);

    // temp 40 below minimum 50 -> forced heating indicator
    await expect(lp.getByTestId("vehicle-status-minsoc")).toContainText("50.0°C");

    await page.reload();
    await expect(lp.getByTestId("vehicle-status-minsoc")).toContainText("50.0°C");
    await lp.getByTestId("loadpoint-settings-button").last().click();
    await expectModalVisible(modal);
    await expect(modal.getByLabel("Min. temperature")).toHaveValue("50");
    await modal.getByRole("button", { name: "Close" }).click();
    await expectModalHidden(modal);

    // value survives restart
    await restart(CONFIG);
    await page.reload();
    await expect(lp.getByTestId("vehicle-status-minsoc")).toContainText("50.0°C");
    await lp.getByTestId("loadpoint-settings-button").last().click();
    await expectModalVisible(modal);
    await expect(modal.getByLabel("Min. temperature")).toHaveValue("50");
  });

  test("min current and phases but no max current for switch device", async ({ page }) => {
    const lp = page.getByTestId("loadpoint").first();
    await lp.getByTestId("loadpoint-settings-button").last().click();
    const modal = page.getByTestId("loadpoint-settings-modal").first();
    await expectModalVisible(modal);
    // min current and phases feed the solar switch-on threshold and stay
    await expect(modal.getByText("Min. Current")).toBeVisible();
    await expect(modal.getByText("Phases")).toBeVisible();
    await expect(modal.getByText("Max. Current")).toHaveCount(0);
  });
});

test("manage boost block periods", async ({ page }) => {
  const lp = page.getByTestId("loadpoint").nth(1);
  const settings = lp.getByTestId("loadpoint-settings-button").last();
  const modal = page.getByTestId("loadpoint-settings-modal");
  const form = modal.getByRole("form", { name: "Boost Block Periods" });
  const add = form.getByRole("button", { name: "Add period" });
  const save = form.getByRole("button", { name: "Save", exact: true });
  const rows = form.getByRole("listitem");
  const blocked = lp.getByRole("status").filter({ hasText: "Automatic boost blocked" });
  const close = modal.getByRole("button", { name: "Close" });

  await settings.click();
  await expectModalVisible(modal);
  await add.click();
  await rows.nth(0).getByLabel("Start").fill("00:00");
  await rows.nth(0).getByLabel("End").fill("12:00");
  await add.click();
  await rows.nth(1).getByLabel("Start").fill("12:00");
  await rows.nth(1).getByLabel("End").fill("00:00");
  await save.click();
  await expect(save).toBeDisabled();
  await close.click();
  await expectModalHidden(modal);
  await expect(blocked).toBeVisible();

  await lp.getByRole("button", { name: "Boost", exact: true }).click();
  await expect(blocked).toHaveCount(0);
  await lp.getByRole("button", { name: "Smart", exact: true }).click();
  await expect(blocked).toBeVisible();

  await settings.click();
  await expectModalVisible(modal);
  await add.click();
  const third = rows.nth(2);
  await third.getByLabel("Days").click();
  await third.getByLabel("Select all").uncheck();
  await third.getByLabel("Monday", { exact: true }).check();
  await third.getByLabel("Start").fill("07:15");
  await third.getByRole("switch", { name: "Active" }).uncheck();
  await save.click();
  await expect(save).toBeDisabled();

  await restart(CONFIG);
  await page.reload();
  await expect(blocked).toBeVisible();
  await settings.click();
  await expectModalVisible(modal);
  await expect(rows).toHaveCount(3);
  await expect(third.getByLabel("Start")).toHaveValue("07:15");
  await expect(third.getByLabel("Days")).toHaveText("Mon");
  await expect(third.getByRole("switch", { name: "Active" })).not.toBeChecked();

  for (let i = 0; i < 3; i++) {
    await rows.first().getByRole("button", { name: "Remove" }).click();
  }
  await save.click();
  await expect(save).toBeDisabled();
  await close.click();
  await expectModalHidden(modal);
  await expect(blocked).toHaveCount(0);
});
