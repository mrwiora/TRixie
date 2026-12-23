# TRixie 2

QR stickers that bring lost things back. A finder scans the sticker and sees how
to reach you. You manage your things in a web app and print the stickers
directly on a Brother P-touch PT-E560BT / PT-D460BT, half-cut and ready to peel.

- **One program, two homes:** the same code runs as a standard server (SQLite)
  or on AWS (Lambda and DynamoDB). Data moves between them with export and import.
- **Access by QR code:** no accounts or passwords. The access QR code tells the
  app which server holds your data and unlocks it.
- **Several workspaces** per installation, for example one per household. They
  cannot see each other.
- **Old stickers keep working** after importing a TRixie 1 database.

## Try it

Needs Go 1.26 and Node 24.

```sh
make
build/trixie workspace create "Home"   # shows the access QR code and link
build/trixie serve                     # http://localhost:8080
```

Printing and camera scanning need HTTPS or `localhost`. Printing also needs
Chrome, Edge or Opera on a computer. On Linux your user must be allowed to use
the port (group `uucp` on Arch, `dialout` on Debian).

## Run it on your own server

```sh
cd deploy/server
echo "TRIXIE_DOMAIN=found.example.com" > .env
docker compose up -d --build
docker compose exec trixie /trixie workspace create "Home"
```

Choose the domain carefully: it is printed on every sticker. If you use another
reverse proxy than the included Caddy, add a rate limit there. New stickers
cannot be guessed, but TRixie 1 signatures are short.

## Run it on AWS

```sh
make lambda
KEY=trixie-$(date +%Y%m%d%H%M%S).zip
aws s3 cp build/lambda.zip s3://YOUR-BUCKET/$KEY
aws cloudformation deploy --stack-name trixie2 --template-file deploy/aws/template.yaml \
  --capabilities CAPABILITY_IAM \
  --parameter-overrides CodeBucket=YOUR-BUCKET CodeKey=$KEY
aws cloudformation describe-stacks --stack-name trixie2 --query "Stacks[0].Outputs"
```

The command line tool works with the AWS database too, using your AWS credentials:

```sh
export TRIXIE_DB=dynamodb:TABLE-FROM-THE-OUTPUTS TRIXIE_PUBLIC_URL=https://ADDRESS-FROM-THE-OUTPUTS
build/trixie workspace create "Home"
```

For your own domain, add `CustomDomain=` and `HostedZoneId=` to the parameters.

## Move from TRixie 1

The old database is only read. Existing stickers keep working if **the old
domain leads to the new installation**.

1. Install TRixie 2 next to the old one. On AWS, leave `CustomDomain` empty for now.
2. Import, using the address that is on your stickers:

   ```sh
   TRIXIE_PUBLIC_URL=https://found.example.com build/trixie import-v1 qr-tracker.db "Home"
   ```

3. Test: take the link of an old sticker and replace the domain with the new
   installation's address. The item must appear.
4. Switch the domain. On AWS it can belong to only one stack: first update the
   old stack with an empty `CustomDomain`, then the new one with your domain.
   Finders see an error for the few minutes in between.
5. Open the access link from step 2.
6. Keep `qr-tracker.db` as a backup. Delete the old installation when all is well.

## Administration

| Command | Purpose |
|---|---|
| `trixie workspace create\|list\|delete` | Manage workspaces |
| `trixie key create <workspace> <name>` | New access QR code, e.g. if you lost all of them |
| `trixie export <workspace>` / `import <file>` | Backup, or move to another installation |

Backups contain names and contact details, but no access codes. The app can
download one too, under Settings.

## How it is built

| Path | Content |
|---|---|
| `server/internal/store` | Storage interface with SQLite and DynamoDB behind it |
| `server/internal/core` | Data model and all rules, written once for both |
| `server/internal/web` | Finder pages, REST API, embedded web app |
| `server/internal/legacy` | TRixie 1 import |
| `web` | Web app (Svelte, TypeScript) |
| `e2e` | Browser tests with a simulated printer |
| `docs/BUGS-FOUND.md` | Bugs found in the predecessors |

Printing lives in its own library, [ptouch-web](../ptouch-web), which any web app
can use. It is included as a package in `web/vendor`.

**Access codes.** An access QR code is a link: `https://<server>/app/#pair=<secret>`.
Browsers never send the part after `#`, and the server stores only a hash of the
secret. Every device can have its own code, which can be deleted separately.

**Stickers.** `HTTPS://FOUND.EXAMPLE.COM/I/K7QX2M9RTB`: ten random characters.
Capital letters need less space in a QR code, so its dots can be bigger.

```sh
make test   # with TRIXIE_TEST_DYNAMODB=http://localhost:8000 also against DynamoDB Local
make e2e    # once before: cd e2e && npx playwright install chromium
```
