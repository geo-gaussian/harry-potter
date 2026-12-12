---
title: Spike Evidence
permalink: /spikes/
---

# 🧪 Spike Evidence

Each spike is a timeboxed investigation. The protected `spike/HP-NNN` tag is the
immutable record; the Discussion carries the narrative and small attachments;
this site is only a readable index. New spikes commit the patch, logs, commands
and provenance in the tagged commit. The historical spikes link their release
assets from their Discussions while their evidence is migrated.

| Spike | Title | Evidence |
| :--- | :--- | :--- |
| HP-056 | R-17 FreeBSD E2E environment | [page]({{ '/spikes/hp-056/' | relative_url }}) · [discussion](https://github.com/geo-gaussian/harry-potter/discussions/108) |
| HP-057 | R-2 loopback persistence | [page]({{ '/spikes/hp-057/' | relative_url }}) · [discussion](https://github.com/geo-gaussian/harry-potter/discussions/109) |
| HP-058 | R-1 per-jail configuration start and stop | [page]({{ '/spikes/hp-058/' | relative_url }}) · [discussion](https://github.com/geo-gaussian/harry-potter/discussions/110) |
| HP-059 | R-9 base.txz extraction | [page]({{ '/spikes/hp-059/' | relative_url }}) · [discussion](https://github.com/geo-gaussian/harry-potter/discussions/111) |

## 📐 Format

- Tag: `spike/HP-NNN`
- Discussion and page title: `Spike HP-NNN: <title>`
- Pages path: `/spikes/hp-nnn/`
- Attachments: run `make check-spike-assets` before uploading them.
