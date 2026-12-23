import assert from "node:assert/strict";
import { test } from "node:test";
import { connect, startTrixie } from "./helpers.js";

test("a second device joins by scanning a picture of the QR code, and can be locked out", async (t) => {
  const trixie = await startTrixie(t);
  const page = await trixie.newPage();
  await connect(page, trixie.pairing);
  await page.getByRole("link", { name: "Settings" }).click();
  await page.getByLabel("For which device?").fill("Phone");
  await page.getByRole("button", { name: "New access code" }).click();
  if (process.env.SHOTS) await page.screenshot({ path: `${process.env.SHOTS}/access.png` });
  const image = await page.getByRole("dialog").getByRole("img").getAttribute("src");
  await page.getByRole("button", { name: "Close" }).click();

  const phone = await trixie.newPage({ viewport: { width: 390, height: 844 } });
  await phone.goto(`${trixie.url}/app/`);
  if (process.env.SHOTS) await phone.screenshot({ path: `${process.env.SHOTS}/connect.png` });
  const picture = (data) => ({ name: "qr.png", mimeType: "image/png", buffer: Buffer.from(data, "base64") });
  await phone.locator("input[type=file]").setInputFiles(picture(image.split(",")[1]));
  await phone.getByText("Connect to “Home”?").waitFor();
  await phone.getByRole("button", { name: "Connect" }).click();
  await phone.getByRole("heading", { name: "Items" }).waitFor();

  page.on("dialog", (dialog) => dialog.accept());
  await page.getByRole("listitem").filter({ hasText: "Phone" }).getByRole("button", { name: "Delete" }).click();
  await page.getByRole("listitem").filter({ hasText: "Phone" }).waitFor({ state: "detached" });
  await phone.reload();
  await phone.getByText("no longer valid").waitFor();
  assert.deepEqual(page.problems, []);
});

test("one app works with two servers, and a foreign link asks first", async (t) => {
  const [home, office] = await Promise.all([startTrixie(t), startTrixie(t)]);
  await office.api("PUT", "workspace", { name: "Office", label: { tape: 12, halfCut: true, text: "code" } });
  const page = await home.newPage();
  await connect(page, home.pairing);
  await page.getByRole("link", { name: "Settings" }).click();
  await page.getByRole("button", { name: "Connect to another one" }).click();
  await page.getByLabel("Or paste the access link").fill(office.pairing);
  await page.getByRole("button", { name: "Connect", exact: true }).click();
  await page.getByText("Connect to “Office”?").waitFor();
  await page.getByText(new URL(office.url).host).waitFor();
  await page.getByRole("button", { name: "Connect", exact: true }).click();
  await page.getByRole("banner").getByText("Office").waitFor();
  assert.equal(await page.getByLabel("Tape width").inputValue(), "12");
  await page.getByRole("button", { name: "Switch" }).click();
  await page.getByRole("banner").getByText("Home").waitFor();
  assert.deepEqual(page.problems, []);
});
