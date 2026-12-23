# witr's apt repository

witr's GitHub releases are an apt repository: beside the `.deb` files, each release has a list of them (`Packages`), signed (`InRelease`), and what users install once (`witr.asc`, `witr.sources`). apt always reads the latest release's.

- `build.sh` makes those files. The `publish` job in `.github/workflows/release.yml` runs it, adds them to the draft release and publishes it.
- `test.sh` installs witr from such a repository with real apt, in containers, signed with a throwaway key. It needs Docker.
- `witr.asc` is the public key. `build.sh` refuses to sign with any other, since users' apt would then reject the repository.

## The signing key

The private key is the secret `APT_SIGNING_KEY` of the repository's `apt-repository` environment, which only `v*` tags can use. To make a key:

```bash
export GNUPGHOME=~/witr-apt-key
mkdir -m 700 "$GNUPGHOME"
gpg --batch --passphrase '' --quick-gen-key "witr apt repository" ed25519 sign never
gpg --armor --export-secret-keys > "$GNUPGHOME/private.asc"
gpg --armor --export > packaging/apt/witr.asc
```

1. Commit `packaging/apt/witr.asc`.
2. In the repository's settings, under Environments, create `apt-repository`, limit its deployments to the tag pattern `v*`, and add the contents of `private.asc` as the secret `APT_SIGNING_KEY`.
3. Keep `private.asc` somewhere safe and offline, and delete the folder.

GitHub never shows a secret again, so without that copy a lost key means a new one, and every user has to download `witr.asc` again. The same goes for replacing a key that leaked: say so in the release notes.
