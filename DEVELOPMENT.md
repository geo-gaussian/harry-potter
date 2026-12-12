## 🗄️ Preserving Spike Evidence

Timeboxed spikes, investigations and other throwaway branches use three
surfaces:

- the **Discussion** is discovery and context;
- the **issue** is the brief timeboxed work wrapper;
- the protected **`spike/HP-NNN` tag** is the evidence of record.

A product release is never used for a spike.

### 🧭 Workflow

1. Open a Discussion titled `Spike HP-NNN: <title>` with only:
   - the question;
   - the context and why it matters;
   - the impact of guessing or delaying;
   - a proposed timebox.

   Do not run experiments, record a verdict or attach evidence yet. The
   Discussion is discovery, not work.

2. Create a brief spike issue from the template, link the Discussion and the
   issue to each other, assign the issue and set it In Progress. The issue
   carries the timebox, base commit, a short definition of done and links; it
   does not duplicate the Discussion or the full probe plan.

3. Run the spike. Put commands, findings and evidence links in Discussion
   comments and keep a short record in the issue. The verdict also belongs in a
   comment; the migrated discussions that show it in the description are
   historical exceptions.

4. Before deleting the scratch branch, record the base and generate the delta:
   ```sh
   git diff --binary <base>..<spike> > changes.patch
   # or, for a commit series:
   git format-patch --stdout <base>..<spike> > changes.patch
   ```

5. Create an evidence commit under `spike/HP-NNN/` containing:
   - `README.md` with the question, environment, commands, verdict and
     follow-ups;
   - `changes.patch` and `base-commit.txt`;
   - sanitised logs or other small output.

6. Tag that commit with an annotated `spike/HP-NNN` tag, push it, and delete the
   scratch branch only after the tag and evidence are recorded.

7. Run `make check-spike-assets`, then attach convenience copies to the
   Discussion. The tagged commit is durable; Discussion attachments are not.
   Large binaries belong in a durable evidence repository or protected archive,
   not in a Discussion or Pages.

8. Add a Pages page titled `Spike HP-NNN: <title>` under `/spikes/hp-nnn/` with
   the base commit and reproduction commands. Pages is a readable index, never
   the record.

9. Record the verdict and follow-ups in the issue, close it when complete, and
   close and lock the Discussion.

### 🧪 Reproducing a Spike

The patch is the delta from the recorded base to the spike result. It is not
self-describing, so `base-commit.txt`, the README and the Pages page must record
the base.

```sh
git checkout <base-commit>
git apply --check spike-HP-NNN.patch
git apply spike-HP-NNN.patch
```

To inspect or clone the complete tagged history instead of applying the patch:

```sh
# After unzipping spike-HP-NNN.bundle.zip
git bundle verify spike-HP-NNN.bundle
git clone spike-HP-NNN.bundle hp-NNN
cd hp-NNN
git log --oneline --decorate -n 5
```

### 🛡️ Tag Protection

The `Protect spike evidence tags` ruleset restricts updates, blocks force pushes
and restricts deletion for `refs/tags/spike/**`, so archived evidence is
read-only while remaining browsable and cloneable. The ruleset is policy, not a
seal: repository administrators can change or remove it, so the conclusion and
the supporting output also belong in the issue and Discussion.

### 🔁 Migration Note

Product releases are reserved for versioned artefacts (`v*`). The four
historical spike releases are migrated to this model: their assets are copied to
the evidence, Discussion and Pages homes, and the releases are marked
pre-release as “Spike evidence — not a product release” until their deletion is
confirmed. Their tags remain protected and their descriptions carry the
verdict/evidence because they were reconstructed after the spike; future spikes
follow the question-only Discussion and comment-based verdict above.