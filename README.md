# se-golib

```sh
git clone https://github.com/<owner>/<repository> se-golib && cd se-golib && ./RUNME.sh ./...
```

That line gets se-golib, installs what the machine lacks and runs the library's tests; it exits
non-zero when anything is broken. The [full documentation](docs/index.md) starts there;
`<owner>/<repository>` is where you got se-golib from.

## What it is

Shared Go code for every project SE serves. A project takes it as a go.mod require pinned to a release tag, so its components share
one library and depend on nothing above them.

## Read on

- [Upgrading](docs/upgrading.md): the steps across each major release.
- [The agent guide](AGENTS.md): everything here stays publishable.

License: MIT, see [LICENSE](LICENSE).
