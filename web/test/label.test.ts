import assert from "node:assert/strict";
import { test } from "node:test";
import jsQR from "jsqr";
import { Bitmap, TAPE_DOTS } from "ptouch-web";
import { placeQr } from "../src/lib/label.ts";

const url = "HTTPS://FOUND.EXAMPLE.COM/I/K7QX2M9RTB";

/** The tape as a phone sees it: unprintable edges included, enlarged. */
function scan(text: string, tape: 9 | 12 | 18 | 24): string | undefined {
  const qr = placeQr(text, tape)!;
  const size = qr.matrix.size * qr.scale;
  const height = Math.floor((tape / 25.4) * 180);
  const picture = new Bitmap(size + 8 * qr.scale, height);
  picture.drawMatrix(qr.matrix, 4 * qr.scale, Math.floor((height - size) / 2), qr.scale);
  const zoom = 3;
  const data = new Uint8ClampedArray(picture.width * picture.height * zoom * zoom * 4).fill(255);
  for (let y = 0; y < picture.height * zoom; y++) {
    for (let x = 0; x < picture.width * zoom; x++) {
      if (picture.get(Math.floor(x / zoom), Math.floor(y / zoom))) data.fill(0, (y * picture.width * zoom + x) * 4, (y * picture.width * zoom + x) * 4 + 3);
    }
  }
  return jsQR(data, picture.width * zoom, picture.height * zoom)?.data;
}

test("QR codes on every usable tape can be read back", () => {
  for (const tape of [9, 12, 18, 24] as const) {
    const qr = placeQr(url, tape)!;
    assert.ok(qr.scale >= 2 && qr.matrix.size * qr.scale <= TAPE_DOTS[tape]);
    assert.equal(scan(url, tape), url, `${tape} mm`);
  }
});

test("upper case URLs give bigger modules", () => {
  assert.ok(placeQr(url, 24)!.matrix.size <= placeQr(url.toLowerCase(), 24)!.matrix.size);
});

test("refuses tape that is too narrow", () => {
  assert.equal(placeQr(url, 6), null);
  assert.equal(placeQr(`HTTPS://${"LONG".repeat(20)}.EXAMPLE.COM/I/K7QX2M9RTB`, 9), null);
});
