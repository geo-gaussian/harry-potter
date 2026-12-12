---
name: Spike
about: Timeboxed investigation that produces evidence and a verdict
title: 'HP-NNN: Spiking '
labels: ''
assignees: ''
---

## 📋 Context

<!-- The question, why it changes the design, the timebox and the base commit. -->

## 🧪 Experiment

<!-- The isolated environment, the exact commands and the scratch branch. -->

## 🧾 Evidence

- [ ] an evidence commit contains `README.md`, `changes.patch`, `base-commit.txt` and sanitised logs
- [ ] the patch is generated with `git diff --binary <base>..<spike>` or `git format-patch`
- [ ] `make check-spike-assets` passes on every attachment
- [ ] the scratch branch is deleted only after the protected tag exists

## 🧭 Naming

- Tag: `spike/HP-NNN`
- Discussion: `Spike HP-NNN: <title>`
- Pages page: `Spike HP-NNN: <title>` at `/spikes/hp-nnn/`

## ✅ Definition of done

- [ ] the evidence commit is tagged `spike/HP-NNN` and the tag is protected
- [ ] the Discussion is closed and locked after the verdict
- [ ] the verdict and follow-ups are linked from the issue
- [ ] no product release is created for the spike

## 🔗 Reference

<!-- Link the research item, affected spec/plan/tasks and follow-up issue. -->
