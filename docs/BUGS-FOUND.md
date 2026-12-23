# Bugs found in the predecessors

Found on 2026-12-23 while reading TRixie 1 and ptouch-webapp for this rewrite.
Neither old project was changed. "Confirmed" means reproduced with a test;
"from the code" means read, not run.

## ptouch-webapp (third party, github.com/the78mole/ptouch-webapp)

| Bug | Severity | Evidence | Here |
|---|---|---|---|
| On 9 and 12 mm tape, dot rows 15 and 30 (9 mm) and 53 (12 mm) print their neighbour's content: `floor(dot / dots * height)` rounds down | low | confirmed, ptouch-web `test/protocol.test.ts` | fixed in ptouch-web |
| QR codes are scaled to fractional dots, so modules differ in size and small codes scan badly | medium | from the code, `makeQrCanvas` | whole dots only |
| Printing does not wait for the asynchronous rendering, so a label with a QR code can come out with old content | medium | from the code, `renderLabel()` without `await` in the print handler | rendering finishes first |

## TRixie 1

| Bug | Severity | Evidence | Here |
|---|---|---|---|
| The AWS sync empties the table before refilling it: finders get errors meanwhile, and an aborted sync leaves the table incomplete | high | from the code, `purgeTable` in `sync-tool/main.go` | no sync, one database |
| The sync ignores `UnprocessedItems` of `BatchWriteItem`, so throttled deletions are silently lost | medium | from the code, same place | transactions |
| The admin app has no login and listens on all interfaces | high | from the code, `ListenAndServe(":"+port)` | access keys |
| Phone numbers go into `wa.me` links unchanged, but WhatsApp accepts only digits with country code | low | from the code, `item.html` | cleaned and validated |
