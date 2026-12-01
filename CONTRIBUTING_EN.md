# Contributing

## Branches

Day-to-day development happens on the `dev` branch. Send PRs to `dev`, never to `main`; `main` is only merged by the maintainer.

## Environment

- Windows amd64 (the product's target platform)
- Go 1.26.10+ (see `go.mod`)
- Node 22+, install dependencies per each `package.json`
- Wails CLI (the version pinned by `go.mod` / `frontend/package.json`)
- NSIS 3.13.0, only if you build the Windows installer

Environment self-check: `node scripts/environment.mjs doctor` (reports only, installs nothing).

## Verification

After making changes, run:

```bash
bash scripts/verify.sh portable
```

For changes involving the Windows build, the installer, or live behavior, run the full verification:

```bash
bash scripts/verify.sh
```

Full verification needs the Wails CLI and MinGW GCC; if you only ran the portable subset, say so in the PR.

## Commit Messages

Use the format `type(scope): summary`, for example `fix(engine): ...`, `docs(o7): ...`, `refactor(settings): ...`. One commit does one thing.

## Documentation Split

- `README.md` keeps only the user and developer entry points.
- Architecture lives in `docs/ARCHITECTURE.md`, verification entry points in `docs/TESTING.md`.
- Before moving or renaming a document, check whether `scripts/workflow.mjs` pins any related phrases.

## Do Not Submit

- Riot game images: the repo only keeps manifest JSON files; images are downloaded at build time from Data Dragon (see `THIRD_PARTY_NOTICES.md`). Do not add image files to the repo.
- Credentials, private keys, tokens, or exported certificate files.
