import assert from "node:assert/strict";
import { test } from "node:test";
import { parsePairingLink } from "../src/lib/pairing.ts";

const secret = "A".repeat(43);

test("reads the server and the secret", () => {
  assert.deepEqual(parsePairingLink(` https://found.example.com/app/#pair=${secret}\n`), {
    server: "https://found.example.com", secret,
  });
  assert.equal(parsePairingLink(`http://localhost:8080/app/#pair=${secret}`)?.server, "http://localhost:8080");
});

test("rejects everything else", () => {
  for (const text of ["", "hello", "https://found.example.com/i/ABC", `javascript:alert(1)#pair=${secret}`,
    "https://found.example.com/app/#pair=short", `https://found.example.com/app/?pair=${secret}`]) {
    assert.equal(parsePairingLink(text), null, text);
  }
});
