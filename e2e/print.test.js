import assert from "node:assert/strict";
import { test } from "node:test";
import { connect, startTrixie } from "./helpers.js";

test("from an empty workspace to printed labels and a finder", async (t) => {
  const trixie = await startTrixie(t);
  const page = await trixie.newPage();
  await connect(page, trixie.pairing);
  assert.ok(!page.url().includes("pair="), "the secret must leave the address bar");

  await page.getByRole("link", { name: "Add owner" }).click();
  await page.getByRole("button", { name: "Add owner" }).click();
  await page.getByLabel("Name").fill("Ada");
  await page.getByLabel("Email").first().fill("ada@example.com");
  await page.getByLabel("Phone").fill("+49 170 1234567");
  await page.getByLabel("WhatsApp").check();
  await page.getByRole("button", { name: "Save" }).click();
  await page.getByText("ada@example.com").waitFor();

  await page.getByRole("link", { name: "Settings" }).click();
  await page.getByLabel("Prefix").fill("KEY");
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await page.getByText("next: KEY-1").waitFor();

  await page.getByRole("link", { name: "Items" }).click();
  await page.getByRole("button", { name: "New item" }).click();
  await page.getByLabel("Quantity").fill("3");
  await page.getByLabel("Description").fill("House keys");
  await page.getByRole("button", { name: "Save" }).click();
  await page.getByText("KEY-3").waitFor();

  await page.getByRole("link", { name: "Labels" }).click();
  if (process.env.SHOTS) await page.screenshot({ path: `${process.env.SHOTS}/labels.png`, fullPage: true });
  await page.getByRole("checkbox", { name: "KEY-2" }).uncheck();
  await page.getByRole("button", { name: "Connect printer" }).click();

  // Wrong tape: nothing may be printed.
  await page.evaluate(() => (window.printer.tape = 12));
  await page.getByRole("button", { name: "Print 2 labels" }).click();
  await page.getByText("The printer has 12 mm tape").waitFor();
  assert.equal(await page.evaluate(() => window.printer.received.length), 103);

  await page.evaluate(() => Object.assign(window.printer, { tape: 24, received: [] }));
  await page.getByRole("button", { name: "Print 2 labels" }).click();
  await page.getByText("Did all labels come out").waitFor();
  const job = await page.evaluate(() => window.printer.received);
  const count = (...bytes) => {
    let n = 0;
    for (let i = 0; i < job.length; i++) if (bytes.every((b, j) => job[i + j] === b)) n++;
    return n;
  };
  assert.equal(count(0x1b, 0x69, 0x7a), 2, "two labels in one job");
  assert.equal(count(0x1b, 0x69, 0x4d, 0x40), 2, "half-cuts");
  assert.equal(count(0x1b, 0x69, 0x4b, 0x00), 1, "only the last label is cut off");
  await page.getByRole("button", { name: "Yes, mark as printed" }).click();
  await page.getByRole("checkbox", { name: "KEY-1" }).waitFor({ state: "detached" });
  assert.equal(await page.getByRole("checkbox", { name: "KEY-2" }).isChecked(), false);

  const items = await trixie.api("GET", "items");
  assert.deepEqual(items.sort((a, b) => a.code.localeCompare(b.code)).map((i) => i.printedAt !== null), [true, false, true]);

  const finder = await trixie.newPage({ locale: "de-DE", viewport: { width: 390, height: 844 } });
  await finder.goto(items[0].url);
  await finder.getByRole("heading", { name: "Sie haben etwas gefunden!" }).waitFor();
  assert.match(await finder.getByRole("link", { name: "WhatsApp" }).getAttribute("href"), /^https:\/\/wa\.me\/491701234567\?text=Hallo/);
  if (process.env.SHOTS) await finder.screenshot({ path: `${process.env.SHOTS}/finder.png` });

  assert.deepEqual(page.problems, []);
  assert.deepEqual(finder.problems, []);
});
