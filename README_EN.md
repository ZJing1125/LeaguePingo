# LeaguePingo

[中文版](README.md)

> An independently developed local companion, not affiliated with Riot Games, Tencent, or OP.GG. Product screens use demo data.
>
> LeaguePingo was created under Riot Games' "Legal Jibber Jabber" policy using assets owned by Riot Games. Riot Games does not endorse or sponsor this project.

LeaguePingo is a local desktop companion for League of Legends on Tencent's China servers. It helps you quickly check both teams' match history, ranks, and champion proficiency during champion select, loading, and between games. The target platform is **Windows amd64**, built with Go, Wails 3, and Vue 3.

## Download & Install

Download the latest test build from the website [lolpingo.top](https://lolpingo.top) or [GitHub Releases](https://github.com/ZJing1125/LeaguePingo/releases). Expand **Assets** under the latest release:

- `leaguepingo.exe`: run directly after downloading, no installation needed.
- `leaguepingo-setup.exe`: installer build, follow the prompts to install.

A new test build is published automatically after every dev update passes full CI. No need to build anything on your gaming PC. [Full download notes](docs/CLOUD_BUILDS.md).

## Features

- **Player overview & match history**: solo/duo and flex ranks, recent performance, most-played champions, mastery, mode filters, pagination, and both teams' details.
- **In-game companion**: sidebar next to the client, loading / in-game quick view, current match data, and last-game review. Hold `~` for a quick peek, or toggle with `Ctrl+Shift+P`, the main window, or the tray.
- **Champion guides**: Hextech Mayhem augments and builds, plus public guides for other supported modes ([sources and scope](docs/HERO_GUIDES.md)). Premade markers only use fields the source actually returns.
- **Optional automation**: auto-accept, honor skipping, return-to-lobby, and auto-queue are all off by default. Configure them independently or disable them all in "Game Assistant" ([behavior boundaries](docs/POST_GAME.md)).

Launch the Tencent China client, sign in, and keep the companion running — it connects automatically. The first time it can't connect, the home page shows a three-step guide. Closing the main window keeps it in the tray; quit from the tray menu.

## Screenshots

Placeholder screenshots for illustration; the actual UI follows the current version:

![Match history overview](website/public/media/overview.webp)
![Champion select player sidebar](website/public/media/pregame.webp)
![In-game quick view](website/public/media/ingame.webp)
![Post-game review](website/public/media/review.webp)
![Hextech Mayhem augment guides](website/public/media/mayhem.webp)

## Limitations

- The product is still in development; live verification on China servers is in progress ([acceptance records](docs/internal/ACCEPTANCE.md)).
- No game injection, no game memory reads, no simulated clicks; no telemetry and no diagnostic uploads. Match summaries are stored locally only; credentials and raw identities are never written to disk.
- All automation is off by default. It never accepts a match, picks a champion, or votes for you.

## Build

To contribute, start with [AGENTS.md](AGENTS.md) and the [current host conventions](docs/ENVIRONMENTS.md), then set up your environment per the [installation notes](docs/INSTALLATION.md). A full Windows build needs Go 1.26.11+, Node 22+, and the pinned Wails CLI:

```bash
# Windows amd64: full verification, build, and local artifact audit
bash scripts/build.sh
# Linux/macOS development: explicit portable subset, no Windows product
bash scripts/verify.sh portable
```

See the [project structure](docs/PROJECT_STRUCTURE.md), [architecture](docs/ARCHITECTURE.md), and [testing entry points](docs/TESTING.md). For contribution guidelines, see [CONTRIBUTING.md](CONTRIBUTING.md).

## License, Privacy & Security

This project uses the [MIT License](LICENSE). See [PRIVACY.md](PRIVACY.md) for the privacy statement and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for third-party attributions. To report a security issue privately, see [SECURITY.md](SECURITY.md).
