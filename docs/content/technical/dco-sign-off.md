---
title: "Contributing with DCO sign-off"
weight: 35
---

Contributions to Chantico requires Developer's Certificate of origin (DCO), as stated in our [contribution guide](https://github.com/chantico-project/.github/blob/main/CONTRIBUTING.md#developer-certificate-of-origin). This document describes several ways to handle DCO sign-off with git for developers wishing to contribute to the Chantico project.

---

## Using DCO sign-off

### Git CLI

This can be configured with git CLI in at least the following ways:

1. **Plain option:** Use the default `git commit -s` command when committing.
2. **Commit message hook:** The repository's [pre-commit](https://pre-commit.com/) configuration includes a `prepare-commit-msg` hook (`dev/signoff.sh`) that adds your sign-off automatically when committing. Install it with `pre-commit install` (see the [coding style guidelines]({{% relref "technical/coding-style-guidelines.md#optional-pre-commit-hooks" %}})). If you previously added your own `prepare-commit-msg` or `commit-msg` hook for sign-offs, remove it from `.git/hooks/`. The hook only signs off your own commits: it leaves merges and commits made during a rebase, cherry-pick or revert alone, so it does not sign off other people's commits on your behalf. Use `git commit --amend -s` or `git rebase --signoff` to add a sign-off in those cases.
3. **Git aliases:** Another option to configure this automatically is with git aliases (shortcuts). In this way you can add the `-s` field to the commit command. Add the following lines to your `~/.gitconfig`.

```
[alias]
  cmsg = commit -s -m
  camend = commit -s --amend
```

To add sign-offs retroactively, use git rebase with signoff option, like so `git rebase --signoff HEAD^^`. Use as many `^` as there are commits in your pull requests. If the commits are already pushed, a force push should be performed afterwards. The DCO status check provides guidance on this process.

### VSCode

When using git from the VSCode IDE there is an option to include DCO sign-off by setting the option "Git: Always Sign Off" (`alwaysSignOff`), either for user or workspace.
