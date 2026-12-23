// Starts the real server binary with an empty database and opens a browser.
import { execFile, spawn } from "node:child_process";
import { mkdtemp, rm } from "node:fs/promises";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { promisify } from "node:util";
import { chromium } from "playwright";

const binary = process.env.TRIXIE_BIN ?? new URL("../build/trixie", import.meta.url).pathname;

function freePort() {
  return new Promise((resolve) => {
    const server = createServer().listen(0, "127.0.0.1", () => {
      const { port } = server.address();
      server.close(() => resolve(port));
    });
  });
}

export async function startTrixie(t) {
  const dir = await mkdtemp(join(tmpdir(), "trixie-e2e-"));
  const port = await freePort();
  const url = `http://localhost:${port}`;
  const env = { ...process.env, TRIXIE_DB: join(dir, "t.db"), TRIXIE_PUBLIC_URL: url, TRIXIE_LISTEN: `127.0.0.1:${port}` };
  const cli = async (...args) => (await promisify(execFile)(binary, args, { env })).stdout;
  const link = (output) => /\S+#pair=\S+/.exec(output)[0];
  const pairing = link(await cli("workspace", "create", "Home"));
  const server = spawn(binary, ["serve"], { env, stdio: "ignore" });
  const browser = await chromium.launch();
  t.after(async () => {
    await browser.close();
    server.kill();
    await rm(dir, { recursive: true, force: true });
  });
  for (let i = 0; !(await fetch(`${url}/health`).catch(() => null))?.ok; i++) {
    if (i > 100) throw new Error("the server did not start");
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
  const api = async (method, path, body) => {
    const response = await fetch(`${url}/api/${path}`, {
      method, body: body && JSON.stringify(body), headers: { Authorization: `Bearer ${pairing.split("#pair=")[1]}` },
    });
    if (!response.ok) throw new Error(`${path}: ${await response.text()}`);
    return response.status === 204 ? null : response.json();
  };
  return { url, pairing, cli, link, api, newPage: (options) => openPage(browser, options) };
}

async function openPage(browser, options) {
  const context = await browser.newContext({ locale: "en-US", ...options });
  const page = await context.newPage();
  page.problems = [];
  page.on("pageerror", (error) => page.problems.push(String(error)));
  page.on("console", (message) => message.type() === "error" && page.problems.push(message.text()));
  page.setDefaultTimeout(8000);
  await page.addInitScript(fakePrinter);
  return page;
}

/** A printer behind the Web Serial API. `window.printer` sees and controls it. */
function fakePrinter() {
  const printer = (window.printer = { tape: 24, received: [], allowed: false });
  const port = {
    readable: null,
    writable: null,
    async open() {
      let input;
      this.readable = new ReadableStream({ start: (controller) => void (input = controller) });
      this.writable = new WritableStream({
        write(chunk) {
          printer.received.push(...chunk);
          if (printer.received.slice(-3).join() === "27,105,83") {
            const status = new Uint8Array(32);
            status.set([0x80, 0x20]);
            status[10] = printer.tape;
            input.enqueue(status);
          }
        },
      });
    },
    async close() {},
  };
  Object.defineProperty(navigator, "serial", {
    value: {
      requestPort: async () => ((printer.allowed = true), port),
      getPorts: async () => (printer.allowed ? [port] : []),
    },
  });
}

export async function connect(page, pairing) {
  await page.goto(pairing);
  await page.getByRole("button", { name: "Connect" }).click();
  await page.getByRole("heading", { name: "Items" }).waitFor();
}
